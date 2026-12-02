package tui

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#22D3EE"))
	helpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#F8FAFC"))
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#34D399")).Bold(true)
	headerStyle = table.DefaultStyles().Header.
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(lipgloss.Color("#8B5CF6")).
			Foreground(lipgloss.Color("#22D3EE")).
			Bold(true)
	selectedStyle = table.DefaultStyles().Selected.
			Foreground(lipgloss.Color("#F8FAFC")).
			Background(lipgloss.Color("#8B5CF6"))
)
