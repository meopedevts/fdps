package internal

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *model) viewInputNames() string {
	var b strings.Builder

	page := lipgloss.JoinVertical(
		lipgloss.Top,
		m.header.Render(),
		m.inputPanel.Render(),
		m.footer.Render(),
	)
	b.WriteString(page)

	return b.String()
}

func (m *model) viewProcessing() string {
	var b strings.Builder

	leftPanel := m.nameList.Render()
	rightPanel := m.logPanel.Render()
	twoColumns := lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftPanel,
		rightPanel,
	)

	page := lipgloss.JoinVertical(
		lipgloss.Top,
		m.header.Render(),
		m.progressBar.Render(),
		twoColumns,
		m.footer.Render(),
	)
	b.WriteString(page)

	return b.String()
}

func (m *model) viewResults() string {
	var b strings.Builder

	leftPanel := m.nameList.Render()
	rightPanel := m.logPanel.Render()
	twoColumns := lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftPanel,
		rightPanel,
	)

	page := lipgloss.JoinVertical(
		lipgloss.Top,
		m.header.Render(),
		twoColumns,
		m.statusReport.Render(),
		m.footer.Render(),
	)
	b.WriteString(page)

	return b.String()
}
