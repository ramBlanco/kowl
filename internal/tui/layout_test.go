package tui

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"kowl/internal/kube"
)

func TestSetPodsUsesNamespaceInAllNamespacesMode(t *testing.T) {
	m := New(nil, "")
	m.setPods([]kube.Pod{
		{Namespace: "default", Name: "api", Phase: "Running"},
		{Namespace: "jobs", Name: "worker", Phase: "Pending"},
	})

	if got := m.table.Rows()[0][0]; got != "default/api" {
		t.Fatalf("pod multi-namespace debe mostrar namespace/nombre, got %q", got)
	}
	if _, ok := m.selectedPod(); !ok {
		t.Fatal("la fila seleccionada debe resolver al pod correspondiente")
	}
}

func TestExecContainerSelectionFlow(t *testing.T) {
	m := New(nil, "default")
	m.client = &kube.Client{}
	m.view = viewContainers
	m.execPod = kube.Pod{Namespace: "default", Name: "demo"}
	m.containers = []kube.Container{
		{Name: "app", State: "Waiting"},
		{Name: "sidecar", State: "Running"},
	}

	updated, cmd := m.updateKey(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)
	if m.containerIdx != 1 {
		t.Fatalf("container index = %d, want 1", m.containerIdx)
	}

	updated, cmd = m.updateKey(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("selecting a running container should start an exec command")
	}
	if m.view != viewPods || m.err != nil {
		t.Fatalf("state after selecting container = view %v, error %v", m.view, m.err)
	}
}

func TestExecContainerSelectionRejectsNonRunningAndCanCancel(t *testing.T) {
	m := New(nil, "default")
	m.view = viewContainers
	m.containers = []kube.Container{{Name: "app", State: "Waiting"}}
	updated, cmd := m.updateKey(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if cmd != nil || m.err == nil || m.view != viewContainers {
		t.Fatalf("non-running container state = command %v, view %v, error %v", cmd, m.view, m.err)
	}

	updated, _ = m.updateKey(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.view != viewPods || m.err != nil {
		t.Fatalf("cancel state = view %v, error %v", m.view, m.err)
	}
}

func TestExecSingleContainerStartsOnlyWhenRunning(t *testing.T) {
	m := New(nil, "default")
	m.client = &kube.Client{}
	updated, cmd := m.Update(execContainersMsg{
		pod:        kube.Pod{Namespace: "default", Name: "demo"},
		containers: []kube.Container{{Name: "app", State: "Waiting"}},
	})
	m = updated.(Model)
	if cmd != nil || m.view != viewPods || m.err == nil {
		t.Fatalf("single non-running container state = command %v, view %v, error %v", cmd, m.view, m.err)
	}

	updated, cmd = m.Update(execContainersMsg{
		pod:        kube.Pod{Namespace: "default", Name: "demo"},
		containers: []kube.Container{{Name: "app", State: "Running"}},
	})
	m = updated.(Model)
	if cmd == nil || m.view != viewPods || m.err != nil {
		t.Fatalf("single running container state = command %v, view %v, error %v", cmd, m.view, m.err)
	}
}

func TestExecFinishedRestoresPodsView(t *testing.T) {
	m := New(nil, "default")
	m.view = viewContainers
	updated, cmd := m.Update(execFinishedMsg{err: errors.New("terminal falló")})
	m = updated.(Model)
	if m.view != viewPods || m.err == nil || cmd == nil {
		t.Fatalf("finished exec state = view %v, error %v, command %v", m.view, m.err, cmd)
	}
}

func TestExecFinishedRefreshesPodsAfterShellExit(t *testing.T) {
	m := New(nil, "default")
	m.view = viewPods
	m.err = errors.New("error anterior")
	updated, cmd := m.Update(execFinishedMsg{})
	m = updated.(Model)
	if m.view != viewPods || !m.loading || m.err != nil || cmd == nil {
		t.Fatalf("successful exec exit state = view %v, loading %v, error %v, command %v", m.view, m.loading, m.err, cmd)
	}
}
