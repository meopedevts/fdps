package progressbar

import (
	"fdps/internal/constants"
	"fmt"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	width          int
	height         int
	progress       progress.Model
	currentFile    string
	processedFiles int
	totalFiles     int
	msgChan        chan tea.Msg
}

func New() *Model {
	prog := progress.New(progress.WithDefaultGradient())

	return &Model{
		progress: prog,
		msgChan:  make(chan tea.Msg, 10),
	}
}

func (m *Model) SetDimensions(width, height int) {
	m.width = width
	m.height = height
	m.progress.Width = width - constants.BoxPadding*6
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	return nil
}

func (m *Model) Render() string {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(constants.ColorPrimary)).
		Padding(constants.BoxPadding).
		Width(m.width - constants.BoxPadding*2)

	if m.currentFile == "" {
		content := lipgloss.JoinVertical(
			lipgloss.Left,
			constants.InfoStyle.Render("🔍 Buscando arquivos... "),
			constants.InfoStyle.Render(fmt.Sprintf("%d arquivos encontrados.", m.totalFiles)),
		)
		return boxStyle.Render(content)
	}

	percent := float64(m.processedFiles) / float64(m.totalFiles)
	progressBar := m.progress.ViewAs(percent)

	currentFileText := ""
	if m.currentFile != "" && m.Progress() != 100 {
		currentFileText = constants.InfoStyle.Render(fmt.Sprintf("📄 Processando: %s", m.currentFile))
	}

	statsText := constants.HelpStyle.Render(fmt.Sprintf("%d/%d arquivos (%.1f%%)",
		m.processedFiles, m.totalFiles, percent*100))

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		progressBar,
		statsText,
		currentFileText,
	)

	return boxStyle.Render(content)
}

func (m *Model) SetTotalFiles(total int) {
	m.totalFiles = total
}

func (m *Model) SetProgress(currentFile string, processed, total int) {
	m.currentFile = currentFile
	m.processedFiles = processed
	m.totalFiles = total
}

func (m *Model) Reset() {
	m.currentFile = ""
	m.processedFiles = 0
	m.totalFiles = 0
}

func (m *Model) CurrentFile() string {
	return m.currentFile
}

func (m *Model) Progress() float64 {
	if m.totalFiles == 0 {
		return 0
	}
	return float64(m.processedFiles) / float64(m.totalFiles)
}

func (m *Model) Channel() chan tea.Msg {
	return m.msgChan
}
