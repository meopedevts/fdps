package header

import (
	"fdps/internal/constants"

	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	width   int
	height  int
	title   string
	msgChan chan tea.Msg
}

func New(title string) *Model {
	return &Model{
		title:   title,
		msgChan: make(chan tea.Msg, 10),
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
	return constants.TitleStyle.Render(m.title)
}

func (m *Model) SetTitle(title string) {
	m.title = title
}

func (m *Model) Channel() chan tea.Msg {
	return m.msgChan
}
