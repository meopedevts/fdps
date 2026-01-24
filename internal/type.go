package internal

import (
	"fdps/internal/ui/footer"
	"fdps/internal/ui/header"
	"fdps/internal/ui/inputpanel"
	"fdps/internal/ui/logpanel"
	"fdps/internal/ui/namelist"
	"fdps/internal/ui/progressbar"
	"fdps/internal/ui/statusreport"

	tea "github.com/charmbracelet/bubbletea"
)

type AppState int

const (
	StateInputNames AppState = iota
	StateProcessing
	StateResults
)

type model struct {
	fullWidth  int
	fullHeight int

	state AppState

	header       *header.Model
	footer       *footer.Model
	inputPanel   *inputpanel.Model
	logPanel     *logpanel.Model
	progressBar  *progressbar.Model
	nameList     *namelist.Model
	statusReport *statusreport.Model

	names             []string
	searchDirectories []string
	baseDir           string

	processingChan chan tea.Msg
}
