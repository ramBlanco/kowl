package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	"kowl/internal/kube"
)

const allNamespaces = "(todos los namespaces)"

type pickKind int

const (
	pickNamespace pickKind = iota
	pickCluster
)

type item struct{ value, label string }

func (i item) FilterValue() string { return i.label }
func (i item) Title() string       { return i.label }
func (i item) Description() string { return "" }

func newPicker(title string) list.Model {
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false
	p := list.New([]list.Item{}, delegate, 80, 20)
	p.Title = title
	p.SetShowStatusBar(false)
	p.SetFilteringEnabled(true)
	p.SetShowHelp(false)
	return p
}

func namespaceItems(names []string) []item {
	items := []item{{value: allNamespaces, label: "Todos los namespaces"}}
	for _, name := range names {
		items = append(items, item{value: name, label: name})
	}
	return items
}

func clusterItems(clusters []kube.ClusterInfo, current string) []item {
	items := make([]item, 0, len(clusters))
	for _, cluster := range clusters {
		name := cluster.Name
		if name == "" {
			name = cluster.ID
		}
		switch {
		case cluster.EKS:
			name = fmt.Sprintf("%s · EKS · %s", name, cluster.Region)
		case cluster.K3D:
			name += " · k3d local"
		}
		if cluster.ID == current {
			name += " · actual"
		}
		items = append(items, item{value: cluster.ID, label: name})
	}
	return items
}
