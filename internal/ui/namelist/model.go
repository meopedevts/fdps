package namelist

import (
	"fdps/internal/constants"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type NameCount struct {
	Name  string
	Count int
}

type Model struct {
	width      int
	height     int
	names      []string
	nameCounts map[string]int
	msgChan    chan tea.Msg
}

func New() *Model {
	return &Model{
		nameCounts: make(map[string]int),
		msgChan:    make(chan tea.Msg, 10),
	}
}

func (m *Model) SetDimensions(width, height int) {
	m.width = width
	m.height = height
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	return nil
}

func (m *Model) Render() string {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(constants.ColorPrimary)).
		Padding(constants.BoxPadding).
		Width(m.width - constants.BoxPadding*2).
		Height(m.height - constants.BoxPadding*2)

	title := constants.SubtitleStyle.Render("👥 Nomes e Matches")

	var content strings.Builder
	content.WriteString(title)
	content.WriteString("\n")

	if len(m.names) == 0 {
		content.WriteString(constants.HelpStyle.Render("Nenhum nome definido"))
	} else {
		for _, name := range m.names {
			count := m.nameCounts[name]
			if count > 0 {
				content.WriteString(constants.SuccessStyle.Render(fmt.Sprintf("✓ %s", name)))
				content.WriteString(constants.InfoStyle.Render(fmt.Sprintf(" (%d)", count)))
			} else {
				content.WriteString(constants.HelpStyle.Render(fmt.Sprintf("○ %s", name)))
				content.WriteString(constants.HelpStyle.Render(" (0)"))
			}
			content.WriteString("\n")
		}
	}

	return boxStyle.Render(content.String())
}

func (m *Model) SetNames(names []string) {
	m.names = names
	for _, name := range names {
		if _, exists := m.nameCounts[name]; !exists {
			m.nameCounts[name] = 0
		}
	}
}

func (m *Model) IncrementName(name string) {
	m.nameCounts[name]++
}

func (m *Model) IncrementNames(names []string) {
	for _, name := range names {
		m.nameCounts[name]++
	}
}

func (m *Model) Reset() {
	m.names = []string{}
	m.nameCounts = make(map[string]int)
}

func (m *Model) GetCounts() map[string]int {
	return m.nameCounts
}

func (m *Model) Channel() chan tea.Msg {
	return m.msgChan
}
