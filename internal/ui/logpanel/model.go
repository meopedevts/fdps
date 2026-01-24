package logpanel

import (
	"fdps/internal/constants"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	width    int
	height   int
	viewport viewport.Model
	logs     []string
	msgChan  chan tea.Msg
}

func New() *Model {
	vp := viewport.New(80, 20)
	vp.SetContent("Aguardando início do processamento...")

	return &Model{
		viewport: vp,
		logs:     []string{},
		msgChan:  make(chan tea.Msg, 100),
	}
}

func (m *Model) SetDimensions(width, height int) {
	m.width = width
	m.height = height

	contentWidth := width - constants.BoxPadding*4
	contentHeight := height - constants.BoxPadding*6

	m.viewport.Width = contentWidth
	m.viewport.Height = contentHeight
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return cmd
}

func (m *Model) Render() string {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(constants.ColorPrimary)).
		Padding(constants.BoxPadding).
		Width(m.width - constants.BoxPadding*2).
		Height(m.height - constants.BoxPadding*2)

	title := constants.SubtitleStyle.Render("📝 Logs do Processamento")

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		m.viewport.View(),
	)

	return boxStyle.Render(content)
}

func (m *Model) AddLog(text string) {
	m.logs = append(m.logs, text)
	m.updateContent()
}

func (m *Model) SetLogs(logs []string) {
	m.logs = logs
	m.updateContent()
}

func (m *Model) Clear() {
	m.logs = []string{}
	m.updateContent()
}

func (m *Model) updateContent() {
	content := strings.Join(m.logs, "\n")
	m.viewport.SetContent(content)
	m.viewport.GotoBottom()
}

func (m *Model) SetContent(content string) {
	m.viewport.SetContent(content)
}

func (m *Model) GotoBottom() {
	m.viewport.GotoBottom()
}

func (m *Model) Channel() chan tea.Msg {
	return m.msgChan
}
