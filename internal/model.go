package internal

import (
	"log/slog"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func InitialModel() tea.Model {
	return defaultModelConfig()
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(
		tea.SetWindowTitle("fdps"),
		textinput.Blink,
	)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.handleWindowResize(msg)

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		switch m.state {
		case StateInputNames:
			return m.handleInputNamesKeys(msg)
		case StateProcessing:
			if msg.String() == "q" {
				return m, tea.Quit
			}
		case StateResults:
			return m.handleResultsKeys(msg)
		}

	case ModelUpdateMessage:
		cmd = msg.ApplyToModel(m)
		cmds = append(cmds, cmd)

		if m.state == StateProcessing && m.processingChan != nil {
			cmds = append(cmds, waitForActivity(m.processingChan))
		}

	default:
		slog.Debug("Tipo de mensagem não reconhecido")
	}

	switch m.state {
	case StateInputNames:
		cmd = m.inputPanel.Update(msg)
		cmds = append(cmds, cmd)
	case StateProcessing:
		cmd = m.logPanel.Update(msg)
		cmds = append(cmds, cmd)
	case StateResults:
		cmd = m.logPanel.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *model) View() string {
	switch m.state {
	case StateInputNames:
		return m.viewInputNames()
	case StateProcessing:
		return m.viewProcessing()
	case StateResults:
		return m.viewResults()
	default:
		return "Estado desconhecido"
	}
}

func (m *model) handleWindowResize(msg tea.WindowSizeMsg) {
	m.fullHeight = msg.Height
	m.fullWidth = msg.Width

	m.header.SetDimensions(msg.Width, 0)
	m.footer.SetDimensions(msg.Width, 0)
	m.inputPanel.SetDimensions(msg.Width, msg.Height)

	halfWidth := msg.Width / 2
	m.nameList.SetDimensions(halfWidth, msg.Height-20)
	m.logPanel.SetDimensions(halfWidth, msg.Height-20)
	m.progressBar.SetDimensions(msg.Width, 0)
	m.statusReport.SetDimensions(msg.Width, 0)
}

func waitForActivity(sub chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		if sub == nil {
			return nil
		}
		msg, ok := <-sub
		if !ok {
			return nil
		}
		return msg
	}
}
