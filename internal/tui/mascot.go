package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// mascotView draws a compact terminal-friendly owl inspired by the KOWL
// mascot artwork. It deliberately uses text rather than image protocols so it
// works in ordinary terminals as well as in Kitty/iTerm.
func mascotView() string {
	rows := []string{
		"  /\\_/\\  ",
		" ( ◉ ◉ ) ",
		"  \\ ▾ /  ",
		"  /|_|\\  ",
	}
	owl := make([]string, len(rows))
	for i, row := range rows {
		switch i {
		case 0:
			owl[i] = lipgloss.NewStyle().Foreground(lipgloss.Color("#8B5CF6")).Render(row)
		case 1:
			owl[i] = lipgloss.NewStyle().Foreground(lipgloss.Color("#22D3EE")).Bold(true).Render(row)
		default:
			owl[i] = lipgloss.NewStyle().Foreground(lipgloss.Color("#F8FAFC")).Render(row)
		}
	}
	return strings.Join(owl, "\n")
}
