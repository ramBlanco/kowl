package tui

import (
	"testing"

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
