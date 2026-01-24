package inputpanel

import (
	"fdps/internal/constants"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type directory string

func (d directory) FilterValue() string {
	return ""
}

func getDirectoriesList(baseDir string) ([]list.Item, error) {
	var directories []list.Item
	isFirst := true

	err := filepath.WalkDir(baseDir, func(path string, d fs.DirEntry, err error) error {
		if d.IsDir() && isFirst {
			isFirst = false
			return nil
		}
		if d.IsDir() {
			directories = append(directories, directory(path))
			return filepath.SkipDir
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return directories, nil
}

type directoryDelegate struct{}

func (d directoryDelegate) Height() int {
	return 1
}

func (d directoryDelegate) Spacing() int {
	return 0
}

func (d directoryDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd {
	return nil
}

func (d directoryDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	dir, ok := listItem.(directory)
	if !ok {
		return
	}

	parts := strings.Split(string(dir), "/")
	str := parts[len(parts)-1]

	if index == m.Index() {
		str = constants.TitleStyle.Render(fmt.Sprintf("> %s", str))
	} else {
		str = fmt.Sprintf("   %s", str)
	}

	fmt.Fprint(w, str)
}

type Model struct {
	width   int
	height  int
	baseDir string

	onFocus int

	textarea textarea.Model
	listDir  list.Model

	selectedDirectories []string

	msgChan chan tea.Msg
}

func New(baseDir string) *Model {
	ta := textarea.New()
	ta.Placeholder = "Digite os nomes, um por linha...\nExemplo:\nJoão Silva\nMaria Santos"
	ta.Focus()
	ta.CharLimit = 5000
	ta.ShowLineNumbers = true

	directories, err := getDirectoriesList(baseDir)
	if err != nil {
		panic(err)
	}

	ld := list.New(directories, directoryDelegate{}, constants.MinWindowWidth, constants.MinWindowHeight)
	ld.SetShowTitle(false)
	ld.SetShowStatusBar(false)
	ld.SetShowHelp(true)
	ld.SetFilteringEnabled(false)
	ld.Styles.Title = constants.TitleStyle
	ld.Styles.HelpStyle = constants.HelpStyle

	return &Model{
		baseDir:  baseDir,
		textarea: ta,
		listDir:  ld,
		msgChan:  make(chan tea.Msg, 10),
	}
}

func (m *Model) SetDimensions(width, height int) {
	m.width = width
	m.height = height

	contentWidth := width - (constants.BoxPadding * 4) - 4
	contentHeight := height - 30 - 2

	if contentWidth < 20 {
		contentWidth = 20
	}
	if contentHeight < 5 {
		contentHeight = 5
	}

	m.textarea.SetWidth(contentWidth)
	m.textarea.SetHeight(contentHeight)

	m.listDir.SetWidth(contentWidth)
	m.listDir.SetHeight(contentHeight)
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	var textAreaCmd, listDirCmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		{
			switch keyPress := msg.String(); keyPress {
			case "tab":
				if m.onFocus == 0 {
					m.onFocus = 1
				} else {
					m.onFocus = 0
				}
			case "enter":
				if m.onFocus == 0 {
					dir := string(m.listDir.SelectedItem().(directory))
					removed := false

					for i, v := range m.selectedDirectories {
						if v == dir {
							m.selectedDirectories = append(m.selectedDirectories[:i], m.selectedDirectories[i+1:]...)
							removed = true
						}
					}
					if !removed {
						m.selectedDirectories = append(m.selectedDirectories, string(dir))
					}
				}
			}
		}
	}

	switch m.onFocus {
	case 0:
		m.listDir, listDirCmd = m.listDir.Update(msg)
	case 1:
		m.textarea, textAreaCmd = m.textarea.Update(msg)
	}

	return tea.Batch(textAreaCmd, listDirCmd)
}

func (m *Model) Render() string {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(constants.ColorSecondary)).
		Padding(constants.BoxPadding).
		Width(m.width - constants.BoxPadding*2)
	boxStyleFocused := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(constants.ColorPrimary)).
		Padding(constants.BoxPadding).
		Width(m.width - constants.BoxPadding*2)

	//dirHelper := utils.BuildHelp(map[string]string{
	//	"k":     "cima",
	//	"j":     "baixo",
	//	"enter": "selecionar",
	//})
	//listDirHelp := utils.HelpMapToList(dirHelper)

	listDirRender := boxStyle.Render(lipgloss.JoinVertical(
		lipgloss.Top,
		m.listDir.View(),
		//strings.Join(listDirHelp, constants.HelpStyle.Render(" • ")),
	))

	textAreaRender := boxStyle.Render(m.textarea.View())
	if m.onFocus == 0 {
		listDirRender = boxStyleFocused.Render(lipgloss.JoinVertical(
			lipgloss.Top,
			m.listDir.View(),
			//strings.Join(listDirHelp, constants.HelpStyle.Render(" • ")),
		))
	} else {
		textAreaRender = boxStyleFocused.Render(m.textarea.View())
	}

	taTitle := constants.SubtitleStyle.Render("📝 Nomes para buscar")
	ldTitle := constants.SubtitleStyle.Render("📁 Selecione os diretórios")

	var formatedSelectedDirectories []string
	for _, v := range m.selectedDirectories {
		parts := strings.Split(v, "/")
		dir := parts[len(parts)-1]
		formatedSelectedDirectories = append(formatedSelectedDirectories, dir)
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		"",
		ldTitle,
		fmt.Sprintf("Diretórios selectionados: %s", strings.Join(formatedSelectedDirectories, ", ")),
		listDirRender,
		"",
		taTitle,
		textAreaRender,
	)

	return content
}

func (m *Model) Value() string {
	return m.textarea.Value()
}

func (m *Model) Directories() []string {
	return m.selectedDirectories
}

func (m *Model) Reset() {
	m.textarea.Reset()
}

func (m *Model) Focus() {
	m.textarea.Focus()
}

func (m *Model) Blur() {
	m.textarea.Blur()
}

func (m *Model) Focused() bool {
	return m.textarea.Focused()
}

func (m *Model) Channel() chan tea.Msg {
	return m.msgChan
}
