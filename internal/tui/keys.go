package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) updateKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "q" && m.view == viewPods {
		if m.followCancel != nil {
			m.followCancel()
		}
		return m, tea.Quit
	}
	if msg.String() == "ctrl+c" && m.view == viewPods {
		if m.followCancel != nil {
			m.followCancel()
		}
		return m, tea.Quit
	}

	switch m.view {
	case viewPods:
		switch msg.String() {
		case "l", "d", "e":
			pod, ok := m.selectedPod()
			if !ok {
				m.err = fmt.Errorf("seleccioná un pod primero")
				return m, nil
			}
			m.err = nil
			if msg.String() == "e" {
				if m.client == nil {
					m.err = fmt.Errorf("cliente Kubernetes no disponible")
					return m, nil
				}
				m.execPod = pod
				m.view = viewContainers
				m.loading = true
				return m, m.loadExecContainers(pod)
			}
			m.textPod = pod
			m.view = viewText
			m.textLoading = true
			m.text = viewport.New(max(1, m.width-4), max(1, m.height-8))
			if msg.String() == "l" {
				m.textKind = textLogs
				m.logLines = nil
				return m, m.loadText(true)
			}
			m.textKind = textDescribe
			return m, m.loadText(false)
		case "n":
			m.err = nil
			m.view = viewPicker
			m.pickKind = pickNamespace
			m.picker = newPicker("Namespaces")
			return m, m.loadNamespaces()
		case "c":
			m.err = nil
			m.view = viewPicker
			m.pickKind = pickCluster
			m.picker = newPicker("Clusters")
			return m, m.loadClusters()
		case "r":
			m.loading = true
			m.err = nil
			return m, m.loadPods()
		}
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	case viewContainers:
		switch msg.String() {
		case "esc":
			m.view = viewPods
			m.loading = false
			m.err = nil
			return m, nil
		case "up", "k":
			if m.containerIdx > 0 {
				m.containerIdx--
			}
			return m, nil
		case "down", "j":
			if m.containerIdx < len(m.containers)-1 {
				m.containerIdx++
			}
			return m, nil
		case "enter":
			if m.containerIdx < 0 || m.containerIdx >= len(m.containers) {
				return m, nil
			}
			container := m.containers[m.containerIdx]
			if container.State != "Running" {
				m.err = fmt.Errorf("el contenedor %q no está Running", container.Name)
				return m, nil
			}
			if m.client == nil {
				m.err = fmt.Errorf("cliente Kubernetes no disponible")
				return m, nil
			}
			m.view = viewPods
			m.err = nil
			return m, m.startExec(m.execPod, container.Name)
		}
		return m, nil
	case viewPicker:
		switch msg.String() {
		case "esc":
			m.view = viewPods
			return m, nil
		case "enter":
			selected, ok := m.picker.SelectedItem().(item)
			if !ok {
				return m, nil
			}
			if m.pickKind == pickNamespace {
				m.namespace = selected.value
				m.view = viewPods
				m.loading = true
				m.err = nil
				return m, m.loadPods()
			}
			m.loading = true
			m.err = nil
			return m, m.switchCluster(selected.value)
		}
		var cmd tea.Cmd
		m.picker, cmd = m.picker.Update(msg)
		return m, cmd
	case viewText:
		switch msg.String() {
		case "esc", "q":
			m.stopFollow()
			m.view = viewPods
			m.err = nil
			return m, nil
		case "r":
			if m.textKind == textLogs {
				m.stopFollow()
				m.logLines = nil
				m.textLoading = true
				m.err = nil
				return m, m.loadText(true)
			}
			m.textLoading = true
			m.err = nil
			return m, m.loadText(false)
		case "f":
			if m.textKind == textLogs {
				if m.following {
					m.stopFollow()
					m.text.SetContent(strings.Join(m.logLines, "\n"))
					return m, nil
				}
				if m.followCh != nil {
					m.stopFollow()
				}
				m.followGen++
				gen := m.followGen
				ctx, cancel := context.WithCancel(context.Background())
				m.followCancel = cancel
				m.err = nil
				return m, m.startFollow(ctx, gen)
			}
		}
		var cmd tea.Cmd
		m.text, cmd = m.text.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) stopFollow() {
	if m.followCancel != nil {
		m.followCancel()
		m.followCancel = nil
	}
	m.following = false
	m.followCh = nil
	m.followGen++
}
