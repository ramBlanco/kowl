package tui

import (
	"fmt"
	"strings"
)

type securityState string

const (
	securityNotInstalled securityState = "NOT_INSTALLED"
	securityChecking     securityState = "CHECKING"
	securityReady        securityState = "READY"
	securityError        securityState = "ERROR"
)

// kubescapeVersion is a display-only planned version. No release is fetched.
const kubescapeVersion = "v4.0.19"

func (m Model) securityView() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", titleStyle.Render("SECURITY INSPECTOR"))
	state := m.securityState
	if state == "" {
		state = securityChecking
	}
	fmt.Fprintf(&b, "Security Inspector: %s\nKubescape: %s\n", state, state)
	fmt.Fprintf(&b, "Versión instalada: —\n")
	fmt.Fprintf(&b, "Versión objetivo prevista: %s\n", kubescapeVersion)
	fmt.Fprintf(&b, "Ubicación: %s\n", valueOrDash(m.securityPath))
	fmt.Fprintf(&b, "Artefactos de seguridad: No inicializados\n")
	if m.securityBusy {
		fmt.Fprintf(&b, "\n%s %s\n", m.spinner.View(), valueOr(m.securityMessage, "Comprobando Kubescape…"))
	}
	switch state {
	case securityNotInstalled:
		b.WriteString("\nLa dependencia Kubescape no se comprueba en esta fase. Su instalación se incorporará posteriormente.\n")
	case securityReady:
		b.WriteString("\nLa dependencia está lista. Esta fase no ejecuta análisis de seguridad.\n")
	case securityError:
		b.WriteString("\nNo se pudo determinar el estado de Kubescape.\n")
	default:
		b.WriteString("\nEsta sección es la pantalla inicial del Security Inspector.\n")
	}
	if m.securityMessage != "" && !m.securityBusy {
		fmt.Fprintf(&b, "\n%s\n", errStyle.Render(m.securityMessage))
	}
	help := "esc volver"
	if !m.securityBusy {
		help += "  r comprobar estado"
	}
	b.WriteString("\n" + helpStyle.Render(help))
	return b.String()
}

func valueOrDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
