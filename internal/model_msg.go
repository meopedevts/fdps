package internal

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type ModelUpdateMessage interface {
	ApplyToModel(m *model) tea.Cmd
}

type LogMessage struct {
	Text string
}

func (msg LogMessage) ApplyToModel(m *model) tea.Cmd {
	m.logPanel.AddLog(msg.Text)
	return nil
}

type ProgressMessage struct {
	CurrentFile    string
	ProcessedFiles int
	TotalFiles     int
}

func (msg ProgressMessage) ApplyToModel(m *model) tea.Cmd {
	m.progressBar.SetProgress(msg.CurrentFile, msg.ProcessedFiles, msg.TotalFiles)
	return nil
}

type FileMatchedMessage struct {
	FilePath string
	Names    []string
}

func (msg FileMatchedMessage) ApplyToModel(m *model) tea.Cmd {
	m.nameList.IncrementNames(msg.Names)

	m.statusReport.IncrementFilesFound()

	m.statusReport.SetNameCounts(m.nameList.GetCounts())

	return nil
}

type ProcessingStartedMessage struct{}

func (msg ProcessingStartedMessage) ApplyToModel(m *model) tea.Cmd {
	m.state = StateProcessing
	m.progressBar.Reset()
	m.header.SetTitle("⚙️ Processando...")
	m.footer.SetHelpText([]string{"q - Sair", "↑↓ - Rolar logs"})
	return nil
}

type ProcessingUpdateMsg struct {
	TotalFiles int
}

func (msg ProcessingUpdateMsg) ApplyToModel(m *model) tea.Cmd {
	m.progressBar.SetTotalFiles(msg.TotalFiles)
	m.statusReport.SetTotalFiles(msg.TotalFiles)

	return nil
}

type ProcessingFinishedMessage struct {
	Success bool
	Error   error
}

func (msg ProcessingFinishedMessage) ApplyToModel(m *model) tea.Cmd {
	m.state = StateResults
	m.statusReport.FinishProcessing()

	if msg.Error != nil {
		m.header.SetTitle("❌ Erro no Processamento")
		m.logPanel.AddLog(fmt.Sprintf("Erro: %v", msg.Error))
	} else {
		m.header.SetTitle("✅ Processamento Concluído!")
	}

	m.footer.SetHelpText([]string{"r - Reiniciar", "q/ESC - Sair", "↑↓ - Rolar"})
	return nil
}
