package footer

import (
	"fdps/internal/constants"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	width    int
	height   int
	helpText []string
	msgChan  chan tea.Msg
}

func New(helpText []string) *Model {
	return &Model{
		helpText: helpText,
		msgChan:  make(chan tea.Msg, 10),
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
	return constants.HelpStyle.Render(strings.Join(m.helpText, " • "))
}

func (m *Model) SetHelpText(helpText []string) {
	m.helpText = helpText
}

func (m *Model) Channel() chan tea.Msg {
	return m.msgChan
}
