package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSecurityInspectorEntryShowsInitialScreen(t *testing.T) {
	m := New(nil, "")
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
	got := updated.(Model)
	if got.view != viewSecurity || !got.securityBusy || cmd == nil {
		t.Fatalf("view=%v busy=%v cmd=%v", got.view, got.securityBusy, cmd)
	}
	if !strings.Contains(got.View(), "SECURITY INSPECTOR") {
		t.Fatal("expected Security Inspector view")
	}
}

func TestSecurityInspectorDisplaysDependencyNotInstalled(t *testing.T) {
	m := New(nil, "")
	m.view = viewSecurity
	m.securityState = securityNotInstalled
	view := m.View()
	for _, expected := range []string{"NOT_INSTALLED", "v4.0.19", "No inicializados", "no se comprueba"} {
		if !strings.Contains(view, expected) {
			t.Errorf("view does not contain %q:\n%s", expected, view)
		}
	}
}

func TestSecurityCheckMessageUpdatesInitialState(t *testing.T) {
	m := New(nil, "")
	m.view = viewSecurity
	m.securityBusy = true
	updated, _ := m.Update(securityCheckFinishedMsg{state: securityNotInstalled, path: "Aún no disponible"})
	got := updated.(Model)
	if got.securityBusy || got.securityState != securityNotInstalled {
		t.Fatalf("unexpected state: busy=%v state=%s", got.securityBusy, got.securityState)
	}
}
