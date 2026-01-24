package internal

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m *model) handleInputNamesKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg.String() {
	case "esc":
		if m.inputPanel.Focused() {
			m.inputPanel.Blur()
		} else {
			m.inputPanel.Focus()
		}
		return m, nil

	case "enter":
		if msg.Alt {
			return m.startProcessing()
		}

	case "ctrl+s":
		return m.startProcessing()
	}

	cmd = m.inputPanel.Update(msg)
	return m, cmd
}

func (m *model) handleResultsKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg.String() {
	case "q", "esc":
		return m, tea.Quit
	case "r":
		m.state = StateInputNames
		m.header.SetTitle("📋 FDPS - Busca de Comprovantes de Pagamento")
		m.footer.SetHelpText([]string{"Ctrl+S - Iniciar", "Ctrl+C - Sair"})
		m.logPanel.Clear()
		m.progressBar.Reset()
		m.nameList.Reset()
		m.statusReport.Reset()
		m.inputPanel.Reset()
		m.inputPanel.Focus()
		return m, nil
	}

	cmd = m.logPanel.Update(msg)
	return m, cmd
}

func (m *model) startProcessing() (tea.Model, tea.Cmd) {
	text := m.inputPanel.Value()
	if strings.TrimSpace(text) == "" {
		return m, nil
	}

	lines := strings.Split(text, "\n")
	m.names = []string{}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			m.names = append(m.names, trimmed)
		}
	}

	if len(m.names) == 0 {
		return m, nil
	}

	m.searchDirectories = m.inputPanel.Directories()

	if len(m.searchDirectories) == 0 {
		return m, nil
	}

	m.state = StateProcessing
	m.logPanel.Clear()
	m.logPanel.AddLog("Iniciando processamento...")
	m.nameList.SetNames(m.names)
	m.statusReport.Reset()
	m.statusReport.StartProcessing()

	return m, m.startProcessingCmd()
}

func (m *model) startProcessingCmd() tea.Cmd {
	names := m.names
	baseDir := m.baseDir
	searchDirectories := m.searchDirectories

	msgChan := make(chan tea.Msg, 100)

	m.processingChan = msgChan

	go func() {
		defer close(msgChan)

		ProcessPDFs(names, searchDirectories, baseDir, msgChan)
	}()

	return waitForActivity(msgChan)
}
