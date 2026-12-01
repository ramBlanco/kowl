package tui

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"kowl/internal/kube"
)

const requestTimeout = 30 * time.Second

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
