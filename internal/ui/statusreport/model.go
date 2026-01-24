package statusreport

import (
	"fdps/internal/constants"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	width        int
	height       int
	totalFiles   int
	filesFound   int
	nameCounts   map[string]int
	startTime    time.Time
	endTime      time.Time
	isProcessing bool
	msgChan      chan tea.Msg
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
		Width(m.width - constants.BoxPadding*2)

	title := constants.SubtitleStyle.Render("📊 Relatório de Status")

	var content strings.Builder
	content.WriteString(title)
	content.WriteString("\n\n")

	content.WriteString(constants.InfoStyle.Render("Estatísticas Gerais:"))
	content.WriteString("\n")
	content.WriteString(fmt.Sprintf("  • Total de arquivos processados: %s\n",
		constants.SuccessStyle.Render(fmt.Sprintf("%d", m.totalFiles))))
	content.WriteString(fmt.Sprintf("  • Arquivos com comprovantes encontrados: %s\n",
		constants.SuccessStyle.Render(fmt.Sprintf("%d", m.filesFound))))

	var duration time.Duration
	if m.isProcessing {
		duration = time.Since(m.startTime)
	} else if !m.endTime.IsZero() {
		duration = m.endTime.Sub(m.startTime)
	}

	if !m.startTime.IsZero() {
		content.WriteString(fmt.Sprintf("  • Tempo de execução: %s\n",
			constants.InfoStyle.Render(formatDuration(duration))))
	}

	if len(m.nameCounts) > 0 {
		content.WriteString("\n")
		content.WriteString(constants.InfoStyle.Render("Comprovantes por Nome:"))
		content.WriteString("\n")

		for name, count := range m.nameCounts {
			if count > 0 {
				content.WriteString(fmt.Sprintf("  • %s: %s\n",
					name,
					constants.SuccessStyle.Render(fmt.Sprintf("%d arquivo(s)", count))))
			} else {
				content.WriteString(fmt.Sprintf("  • %s: %s\n",
					name,
					constants.HelpStyle.Render("0 arquivo(s)")))
			}
		}
	}

	return boxStyle.Render(content.String())
}

func (m *Model) StartProcessing() {
	m.startTime = time.Now()
	m.isProcessing = true
	m.filesFound = 0
	m.totalFiles = 0
}

func (m *Model) FinishProcessing() {
	m.endTime = time.Now()
	m.isProcessing = false
}

func (m *Model) SetTotalFiles(total int) {
	m.totalFiles = total
}

func (m *Model) IncrementFilesFound() {
	m.filesFound++
}

func (m *Model) SetNameCounts(counts map[string]int) {
	m.nameCounts = counts
}

func (m *Model) UpdateNameCount(name string, count int) {
	m.nameCounts[name] = count
}

func (m *Model) Reset() {
	m.totalFiles = 0
	m.filesFound = 0
	m.nameCounts = make(map[string]int)
	m.startTime = time.Time{}
	m.endTime = time.Time{}
	m.isProcessing = false
}

func (m *Model) Channel() chan tea.Msg {
	return m.msgChan
}

func formatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	} else if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	} else {
		minutes := int(d.Minutes())
		seconds := int(d.Seconds()) % 60
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
}
