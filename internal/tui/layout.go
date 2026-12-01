package tui

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/viewport"
)

func (m *Model) resize(width, height int) {
	if width < 40 {
		width = 40
	}
	if height < 12 {
		height = 12
	}
	m.width, m.height = width, height
	columns := []table.Column{
		{Title: "POD", Width: max(12, width/4)},
		{Title: "NAMESPACE", Width: max(10, width/6)},
		{Title: "ESTADO", Width: 12},
		{Title: "READY", Width: 7},
		{Title: "REINICIOS", Width: 10},
		{Title: "NODO", Width: max(10, width/5)},
	}
	total := 0
	for _, col := range columns {
		total += col.Width
	}
	if total > width-4 {
		columns[0].Width = max(10, columns[0].Width-(total-(width-4)))
	}
	m.table.SetColumns(columns)
	m.table.SetWidth(width - 2)
	m.table.SetHeight(max(3, height-8))
	if m.text.Width > 0 {
		m.text = viewport.New(width-4, height-8)
	}
	if m.picker.Width() > 0 {
		m.picker.SetSize(width-4, height-6)
	}
}
