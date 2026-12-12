package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"kowl/internal/aws"
	"kowl/internal/kube"
	appversion "kowl/internal/version"
)

type view int

const (
	viewPods view = iota
	viewPicker
	viewText
	viewContainers
	viewSecurity
)

type textKind int

const (
	textLogs textKind = iota
	textDescribe
)

type Model struct {
	client    *kube.Client
	namespace string
	view      view
	pods      []kube.Pod

	table   table.Model
	picker  list.Model
	text    viewport.Model
	spinner spinner.Model

	pickKind     pickKind
	containers   []kube.Container
	containerIdx int
	execPod      kube.Pod
	textKind     textKind
	textPod      kube.Pod
	textLoading  bool

	textUpdated time.Time

	following    bool
	followGen    int
	followCh     <-chan string
	followCancel context.CancelFunc
	logLines     []string

	loading         bool
	loadLabel       string
	err             error
	securityState   securityState
	securityPath    string
	securityBusy    bool
	securityMessage string
	awsProfile      string
	eksClusters     []aws.EKSCluster
	eksCleanup      func() error
	width           int
	height          int
}

func New(client *kube.Client, namespace string) Model {
	t := table.New(table.WithFocused(true))

	t.SetStyles(table.Styles{
		Header:   headerStyle,
		Cell:     table.DefaultStyles().Cell,
		Selected: selectedStyle,
	})

	s := spinner.New()
	s.Spinner = spinner.Dot
	if namespace == "" {
		namespace = allNamespaces
	}
	m := Model{
		client:    client,
		namespace: namespace,
		view:      viewPods,
		table:     t,
		spinner:   s,
		width:     80,
		height:    24,
	}
	m.resize(80, 24)
	return m
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		if m.loading || m.textLoading || (m.view == viewSecurity && m.securityBusy) {
			return m, cmd
		}
		return m, cmd
	case podsLoadedMsg:
		m.loading = false
		m.loadLabel = ""
		m.loadLabel = ""
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.err = nil
			m.setPods(msg.pods)
		}
		return m, nil
	case itemsLoadedMsg:
		m.loading = false
		m.loadLabel = ""
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		items := make([]list.Item, 0, len(msg.items))
		for _, it := range msg.items {
			items = append(items, item{value: it.value, label: it.label})
		}
		m.picker.SetItems(items)
		return m, nil
	case awsProfilesLoadedMsg:
		m.loading = false
		m.loadLabel = ""
		if msg.err != nil {
			m.view = viewPods
			m.err = msg.err
			return m, nil
		}
		if len(msg.items) == 0 {
			m.view = viewPods
			m.err = fmt.Errorf("no se encontraron perfiles AWS en la configuración local")
			return m, nil
		}
		items := make([]list.Item, 0, len(msg.items))
		for _, it := range msg.items {
			items = append(items, item{value: it.value, label: it.label})
		}
		m.picker.SetItems(items)
		return m, nil
	case awsProfileValidatedMsg:
		m.loading = true
		m.loadLabel = "Consultando clusters EKS…"
		m.awsProfile = msg.profile
		return m, m.loadEKSClusters(msg.profile)
	case ssoLoginRequiredMsg:
		m.loading = false
		m.loadLabel = ""
		m.loading = true
		m.loadLabel = "Esperando autenticación AWS SSO…"
		m.view = viewPods
		m.err = nil
		return m, m.startSSOLogin(msg.profile)
	case execContainersMsg:
		m.loading = false
		m.loadLabel = ""
		if msg.err != nil {
			m.view = viewPods
			m.err = msg.err
			return m, nil
		}
		if len(msg.containers) == 0 {
			m.view = viewPods
			m.err = fmt.Errorf("el pod no tiene contenedores regulares")
			return m, nil
		}
		m.execPod = msg.pod
		m.containers = msg.containers
		m.containerIdx = 0
		if len(msg.containers) == 1 {
			container := msg.containers[0]
			if container.State != "Running" {
				m.view = viewPods
				m.err = fmt.Errorf("el contenedor %q no está Running (estado: %s)", container.Name, container.State)
				return m, nil
			}
			m.err = nil
			return m, m.startExec(msg.pod, container.Name)
		}
		m.view = viewContainers
		m.err = nil
		return m, nil
	case execFinishedMsg:
		m.view = viewPods
		m.loading = true
		m.loadLabel = "Cargando pods…"
		m.err = nil
		if msg.err != nil {
			m.err = msg.err
		}
		return m, tea.Batch(tea.ClearScreen, m.loadPods())
	case securityCheckFinishedMsg:
		if m.view != viewSecurity {
			return m, nil
		}
		m.securityBusy = false
		m.securityState = msg.state
		m.securityPath = msg.path
		m.securityMessage = ""
		m.err = nil
		return m, nil
	case textLoadedMsg:
		m.textLoading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.err = nil
			m.text.SetContent(msg.content)
			m.text.GotoTop()
			m.textUpdated = time.Now()
		}
		return m, nil
	case clusterSwitchedMsg:
		m.loading = false
		m.loadLabel = ""
		if msg.err != nil {
			m.err = msg.err
			m.view = viewPods
		} else {
			if m.eksCleanup != nil {
				_ = m.eksCleanup()
				m.eksCleanup = nil
			}
			m.client = msg.client
			m.awsProfile = ""
			m.namespace = allNamespaces
			m.view = viewPods
			m.err = nil
			if m.client != nil {
				return m, m.loadPods()
			}
			m.setPods(nil)
			return m, nil
		}
		return m, nil
	case eksProfileReadyMsg:
		m.loading = false
		m.loadLabel = ""
		if msg.err != nil {
			m.awsProfile = ""
			m.view = viewPods
			m.err = msg.err
			return m, nil
		}
		if len(msg.items) == 0 {
			m.awsProfile = ""
			m.view = viewPods
			m.err = fmt.Errorf("no se encontraron clusters EKS para el perfil %q", msg.profile)
			return m, nil
		}
		m.awsProfile = msg.profile
		m.eksClusters = msg.clusters
		m.picker = newPicker("Clusters EKS · " + msg.profile)
		pickerItems := make([]list.Item, 0, len(msg.items))
		for _, it := range msg.items {
			pickerItems = append(pickerItems, item{value: it.value, label: it.label})
		}
		m.picker.SetItems(pickerItems)
		m.pickKind = pickEKSCluster
		m.view = viewPicker
		m.err = nil
		return m, nil
	case eksClusterSelectedMsg:
		m.loading = false
		m.loadLabel = ""
		if msg.err != nil {
			if msg.cleanup != nil {
				_ = msg.cleanup()
			}
			m.view = viewPods
			m.err = msg.err
			return m, nil
		}
		if msg.client == nil || msg.cleanup == nil {
			if msg.cleanup != nil {
				_ = msg.cleanup()
			}
			m.view = viewPods
			m.err = fmt.Errorf("no se pudo inicializar el acceso temporal a EKS")
			return m, nil
		}
		if m.eksCleanup != nil {
			_ = m.eksCleanup()
			m.eksCleanup = nil
		}
		m.client = msg.client
		m.eksCleanup = msg.cleanup
		m.namespace = allNamespaces
		m.awsProfile = msg.profile
		m.view = viewPods
		m.err = nil
		return m, m.loadPods()
	case ssoLoginFinishedMsg:
		m.loading = false
		m.loadLabel = ""
		if msg.err != nil {
			m.awsProfile = ""
			m.view = viewPods
			m.err = fmt.Errorf("no se pudo autenticar el perfil %q: %w", msg.profile, msg.err)
			return m, nil
		}
		m.err = nil
		m.loading = true
		m.loadLabel = "Consultando clusters EKS…"
		m.awsProfile = msg.profile
		return m, m.loadEKSClusters(msg.profile)
	case followStartedMsg:
		if msg.gen != m.followGen {
			return m, nil
		}
		if msg.err != nil {
			if m.followCancel != nil {
				m.followCancel()
				m.followCancel = nil
			}
			m.following = false
			m.err = msg.err
			return m, nil
		}
		m.followCh = msg.ch
		m.following = true
		return m, waitForLogLines(msg.gen, msg.ch)
	case logLinesMsg:
		if msg.gen != m.followGen {
			return m, nil
		}
		m.logLines = append(m.logLines, msg.lines...)
		m.text.SetContent(strings.Join(m.logLines, "\n"))
		m.text.GotoBottom()
		if msg.closed {
			m.following = false
			m.followCh = nil
		} else if m.following {
			return m, waitForLogLines(msg.gen, m.followCh)
		}
		return m, nil
	case tea.KeyMsg:
		return m.updateKey(msg)
	}

	switch m.view {
	case viewPods:
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	case viewPicker:
		var cmd tea.Cmd
		m.picker, cmd = m.picker.Update(msg)
		return m, cmd
	case viewText:
		var cmd tea.Cmd
		m.text, cmd = m.text.Update(msg)
		return m, cmd
	case viewSecurity:
		return m, nil
	}
	return m, nil
}

func (m Model) View() string {
	var b strings.Builder
	switch m.view {
	case viewPods:
		clusterName := "cluster actual"
		var marker string
		if m.client != nil {
			cluster := m.client.ClusterInfo
			clusterName = cluster.ID
			if cluster.Name != "" {
				clusterName = cluster.Name
			}
			if cluster.EKS {
				marker = " · EKS " + cluster.Region
			} else if cluster.K3D {
				marker = " · k3d local"
			}
		} else if m.awsProfile != "" {
			clusterName = "AWS " + m.awsProfile
		}
		fmt.Fprintf(&b, "%s  %s\n", mascotView(), titleStyle.Render("kowl "+appversion.Value+"  /  "+clusterName+marker))
		fmt.Fprintf(&b, "Namespace: %s\n\n", m.namespace)
		if m.loading {
			label := m.loadLabel
			if label == "" {
				label = "Cargando pods…"
			}
			fmt.Fprintf(&b, "%s %s\n", m.spinner.View(), label)
		} else {
			b.WriteString(m.table.View())
			if len(m.pods) == 0 && m.err == nil {
				b.WriteString("\nNo hay pods en este namespace.\n")
			}
		}
		if m.err != nil {
			fmt.Fprintf(&b, "\n%s\n", errStyle.Render(m.err.Error()))
		}
		b.WriteString("\n" + helpStyle.Render("↑/↓ navegar  l logs  d detalle  e exec  n namespace  c cluster  a AWS/EKS  s Security Inspector  r actualizar  q salir"))
	case viewSecurity:
		return m.securityView()
	case viewPicker:
		title := "Seleccionar namespace"
		if m.pickKind == pickCluster {
			title = "Seleccionar cluster"
		} else if m.pickKind == pickAWSProfile {
			title = "Seleccionar perfil AWS"
		} else if m.pickKind == pickEKSCluster {
			title = "Seleccionar cluster EKS"
		}
		fmt.Fprintf(&b, "%s\n\n%s", titleStyle.Render(title), m.picker.View())
		b.WriteString("\n" + helpStyle.Render("↑/↓ mover  / filtrar  enter elegir  esc volver"))
		if m.loading {
			label := m.loadLabel
			if label == "" {
				label = "Cargando…"
			}
			b.WriteString("\n" + m.spinner.View() + " " + label)
		}
	case viewContainers:
		fmt.Fprintf(&b, "%s  Namespace: %s · Pod: %s\n\n", titleStyle.Render("Seleccionar contenedor"), m.execPod.Namespace, m.execPod.Name)
		if m.loading {
			fmt.Fprintf(&b, "%s Cargando contenedores…\n", m.spinner.View())
		} else {
			for i, container := range m.containers {
				marker := "  "
				if i == m.containerIdx {
					marker = "› "
				}
				stateStyle := helpStyle
				if container.State != "Running" {
					stateStyle = errStyle
				}
				fmt.Fprintf(&b, "%s%-30s %s\n", marker, container.Name, stateStyle.Render(container.State))
			}
		}
		if m.err != nil {
			fmt.Fprintf(&b, "\n%s\n", errStyle.Render(m.err.Error()))
		}
		b.WriteString("\n" + helpStyle.Render("↑/↓ mover  enter elegir  esc volver"))
	case viewText:
		title := "Detalle"
		if m.textKind == textLogs {
			title = "Logs · " + m.textPod.Namespace + "/" + m.textPod.Name
			if m.following {
				title += " · siguiendo"
			}
		}
		fmt.Fprintf(&b, "%s\n\n", titleStyle.Render(title))
		if m.textLoading {
			fmt.Fprintf(&b, "%s Cargando…\n", m.spinner.View())
		} else {
			b.WriteString(m.text.View())
		}
		if m.err != nil {
			fmt.Fprintf(&b, "\n%s\n", errStyle.Render(m.err.Error()))
		}
		help := "↑/↓ mover  pgup/pgdn página  r recargar  esc/q volver"
		if m.textKind == textLogs {
			help += "  f seguir/detener"
		}
		b.WriteString("\n" + helpStyle.Render(help))
	}
	return b.String()
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.loadPods())
}

func (m Model) Close() error {
	if m.eksCleanup == nil {
		return nil
	}
	err := m.eksCleanup()
	m.eksCleanup = nil
	return err
}

func (m *Model) selectedPod() (kube.Pod, bool) {
	row := m.table.SelectedRow()
	if len(row) == 0 {
		return kube.Pod{}, false
	}
	for _, pod := range m.pods {
		name := pod.Name
		if m.namespace == allNamespaces {
			name = pod.Namespace + "/" + pod.Name
		}
		if name == row[0] {
			return pod, true
		}
	}
	return kube.Pod{}, false
}
