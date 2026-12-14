package tui

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"
	"k8s.io/client-go/tools/remotecommand"
	"kowl/internal/aws"
	"kowl/internal/kube"
)

const requestTimeout = 30 * time.Second

func (m Model) checkSecurityState() tea.Cmd {
	return func() tea.Msg {
		return securityCheckFinishedMsg{state: securityNotInstalled, path: "Aún no disponible"}
	}
}

func (m Model) loadPods() tea.Cmd {
	client, namespace := m.client, m.namespace
	if namespace == allNamespaces {
		namespace = ""
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		pods, err := client.ListPods(ctx, namespace)
		return podsLoadedMsg{pods: pods, err: err}
	}
}

func (m Model) loadNamespaces() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		names, err := client.Namespaces(ctx)
		if err != nil {
			return itemsLoadedMsg{err: err}
		}
		return itemsLoadedMsg{items: namespaceItems(names)}
	}
}

func (m Model) loadClusters() tea.Cmd {
	items := clusterItems(m.client.Clusters(), m.client.Cluster)
	return func() tea.Msg {
		return itemsLoadedMsg{items: items}
	}
}

func (m Model) loadAWSProfiles() tea.Cmd {
	return func() tea.Msg {
		profiles, err := aws.ListProfiles()
		if err != nil {
			return awsProfilesLoadedMsg{err: err}
		}
		return awsProfilesLoadedMsg{items: awsProfileItems(profiles)}
	}
}

func (m Model) loadEKSClusters(profile string) tea.Cmd {
	profilesCmd := func() tea.Msg {
		if err := aws.ValidateProfile(profile); err != nil {
			return eksProfileReadyMsg{profile: profile, err: err}
		}
		profiles, err := aws.ListProfiles()
		if err != nil {
			return eksProfileReadyMsg{profile: profile, err: err}
		}
		region := ""
		for _, candidate := range profiles {
			if candidate.Name == profile {
				region = candidate.Region
				break
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		clusters, err := aws.ListEKSClusters(ctx, profile, region)
		if err != nil {
			return eksProfileReadyMsg{profile: profile, err: err}
		}
		return eksProfileReadyMsg{profile: profile, clusters: clusters, items: eksClusterItems(clusters)}
	}
	return profilesCmd
}

func (m Model) selectEKSCluster(name string) tea.Cmd {
	profile := m.awsProfile
	var selected aws.EKSCluster
	for _, cluster := range m.eksClusters {
		if cluster.Name == name {
			selected = cluster
			break
		}
	}
	return func() tea.Msg {
		client, cleanup, err := kube.NewEKSClient(selected, profile)
		return eksClusterSelectedMsg{client: client, cleanup: cleanup, profile: profile, err: err}
	}
}

func (m Model) startSSOLogin(profile string) tea.Cmd {
	return tea.Exec(&awsLoginCommand{profile: profile}, func(err error) tea.Msg {
		return ssoLoginFinishedMsg{profile: profile, err: err}
	})
}

type awsLoginCommand struct {
	profile string
	stdin   io.Reader
	stdout  io.Writer
	stderr  io.Writer
}

func (c *awsLoginCommand) Run() error {
	cmd, err := aws.Login(c.profile)
	if err != nil {
		return fmt.Errorf("preparando inicio de sesión SSO para %q: %w", c.profile, err)
	}
	cmd.Stdin = c.stdin
	cmd.Stdout = c.stdout
	cmd.Stderr = c.stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("iniciando sesión SSO para %q: %w", c.profile, err)
	}
	if err := aws.ValidateProfile(c.profile); err != nil {
		return fmt.Errorf("la sesión del perfil %q no pudo validarse: %w", c.profile, err)
	}
	return nil
}

func (c *awsLoginCommand) SetStdin(r io.Reader)  { c.stdin = r }
func (c *awsLoginCommand) SetStdout(w io.Writer) { c.stdout = w }
func (c *awsLoginCommand) SetStderr(w io.Writer) { c.stderr = w }

func (m Model) loadText(logs bool) tea.Cmd {
	client, pod := m.client, m.textPod
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		if logs {
			content, err := client.PodLogs(ctx, pod.Namespace, pod.Name, 500)
			return textLoadedMsg{content: content, err: err}
		}
		content, err := client.DescribePod(ctx, pod.Namespace, pod.Name)
		return textLoadedMsg{content: content, err: err}
	}
}

func (m Model) switchCluster(cluster string) tea.Cmd {
	kubeconfig := m.client.Kubeconfig
	return func() tea.Msg {
		client, err := kube.NewClient(kubeconfig, cluster)
		return clusterSwitchedMsg{client: client, err: err}
	}
}

func (m Model) startFollow(ctx context.Context, gen int) tea.Cmd {
	client, pod := m.client, m.textPod
	return func() tea.Msg {
		ch, err := client.FollowLogs(ctx, pod.Namespace, pod.Name, 500)
		return followStartedMsg{gen: gen, ch: ch, err: err}
	}
}

func (m Model) loadExecContainers(pod kube.Pod) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		corePod, err := client.Pod(ctx, pod.Namespace, pod.Name)
		if err != nil {
			return execContainersMsg{pod: pod, err: err}
		}
		if corePod.Status.Phase != "Running" {
			return execContainersMsg{pod: pod, err: fmt.Errorf("el pod no está Running (estado: %s)", corePod.Status.Phase)}
		}
		return execContainersMsg{pod: pod, containers: kube.SelectableContainers(corePod)}
	}
}

func (m Model) startExec(pod kube.Pod, container string) tea.Cmd {
	client, cluster := m.client, m.client.ClusterInfo
	clusterName := cluster.Name
	if clusterName == "" {
		clusterName = cluster.ID
	}
	if clusterName == "" {
		clusterName = "cluster actual"
	}
	return tea.Exec(&execCommand{
		client:    client,
		pod:       pod,
		container: container,
		cluster:   clusterName,
	}, func(err error) tea.Msg {
		return execFinishedMsg{err: err}
	})
}

type execCommand struct {
	client    *kube.Client
	pod       kube.Pod
	container string
	cluster   string
}

func (c *execCommand) Run() error {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return fmt.Errorf("exec interactivo requiere una terminal (TTY)")
	}
	width, height, err := term.GetSize(fd)
	if err != nil || width < 1 || height < 1 {
		width, height = 80, 24
	}
	fmt.Fprint(os.Stdout, "\x1b[?1049h\x1b[?2004l")
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprint(os.Stdout, "\x1b[?1049l\x1b[?25h\x1b[?2004h")
		return fmt.Errorf("activando modo terminal: %w", err)
	}
	defer func() {
		_ = term.Restore(fd, oldState)
		fmt.Fprint(os.Stdout, "\x1b[?1049l\x1b[?25h\x1b[?2004h")
	}()
	fmt.Fprintf(os.Stdout,
		"\x1b[38;5;45mKowl Exec\x1b[0m · Cluster: %s · Namespace: %s · Pod: %s · Container: %s\r\n"+
			"\x1b[38;5;245mCtrl+D salir · Ctrl+C interrumpir el proceso remoto\x1b[0m\r\n\r\n",
		c.cluster, c.pod.Namespace, c.pod.Name, c.container)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	queue := &terminalSizeQueue{
		sizes: make(chan remotecommand.TerminalSize, 1),
		done:  make(chan struct{}),
	}
	queue.update(remotecommand.TerminalSize{Width: uint16(width), Height: uint16(height)})
	signals := make(chan os.Signal, 1)
	watchTerminalResize(signals)
	watchDone := make(chan struct{})
	go func() {
		defer close(watchDone)
		for {
			select {
			case <-ctx.Done():
				return
			case <-signals:
				w, h, err := term.GetSize(fd)
				if err != nil || w < 1 || h < 1 {
					continue
				}
				queue.update(remotecommand.TerminalSize{Width: uint16(w), Height: uint16(h)})
			}
		}
	}()
	defer func() {
		cancel()
		close(queue.done)
		<-watchDone
	}()
	err = c.client.Exec(ctx, c.pod.Namespace, c.pod.Name, c.container, kube.ExecOptions{
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Tty:    true,
		Size:   queue,
	})
	if err != nil {
		return fmt.Errorf("sesión exec (%s): %w", c.header(), err)
	}
	return nil
}

func watchTerminalResize(signals chan<- os.Signal) {
	signalNotifyResize(signals)
}

func (c *execCommand) header() string {
	return fmt.Sprintf("Cluster %s, namespace %s, pod %s, contenedor %s", c.cluster, c.pod.Namespace, c.pod.Name, c.container)
}

func (c *execCommand) SetStdin(io.Reader)  {}
func (c *execCommand) SetStdout(io.Writer) {}
func (c *execCommand) SetStderr(io.Writer) {}

type terminalSizeQueue struct {
	sizes chan remotecommand.TerminalSize
	done  chan struct{}
}

func (q *terminalSizeQueue) Next() *remotecommand.TerminalSize {
	select {
	case size := <-q.sizes:
		return &size
	case <-q.done:
		return nil
	}
}

func (q *terminalSizeQueue) update(size remotecommand.TerminalSize) {
	if q.sizes == nil || q.done == nil {
		return
	}
	select {
	case <-q.done:
		return
	default:
	}
	select {
	case q.sizes <- size:
	default:
		select {
		case <-q.sizes:
		default:
		}
		select {
		case q.sizes <- size:
		default:
		}
	}
}

func waitForLogLines(gen int, ch <-chan string) tea.Cmd {
	return func() tea.Msg {
		line, ok := <-ch
		if !ok {
			return logLinesMsg{gen: gen, closed: true}
		}
		lines := []string{line}
		for len(lines) < 100 {
			select {
			case line, ok := <-ch:
				if !ok {
					return logLinesMsg{gen: gen, lines: lines, closed: true}
				}
				lines = append(lines, line)
			default:
				return logLinesMsg{gen: gen, lines: lines}
			}
		}
		return logLinesMsg{gen: gen, lines: lines}
	}
}

func (m *Model) setPods(pods []kube.Pod) {
	m.pods = pods
	rows := make([]table.Row, 0, len(pods))
	for _, pod := range pods {
		name := pod.Name
		if m.namespace == allNamespaces {
			name = pod.Namespace + "/" + pod.Name
		}
		rows = append(rows, table.Row{name, pod.Namespace, pod.Phase, pod.Ready, fmt.Sprint(pod.Restarts), pod.Node})
	}
	m.table.SetRows(rows)
}
