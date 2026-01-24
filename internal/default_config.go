package internal

import (
	"fdps/internal/ui/footer"
	"fdps/internal/ui/header"
	"fdps/internal/ui/inputpanel"
	"fdps/internal/ui/logpanel"
	"fdps/internal/ui/namelist"
	"fdps/internal/ui/progressbar"
	"fdps/internal/ui/statusreport"
	"os"
)

func defaultModelConfig() *model {
	currentDir, _ := os.Getwd()
	version := "v1.1.1"

	return &model{
		state:        StateInputNames,
		baseDir:      currentDir,
		header:       header.New("📋 FDPS - Busca de Comprovantes de Pagamento | " + version),
		footer:       footer.New([]string{"Ctrl+S - Iniciar", "Ctrl+C - Sair"}),
		inputPanel:   inputpanel.New(currentDir),
		logPanel:     logpanel.New(),
		progressBar:  progressbar.New(),
		nameList:     namelist.New(),
		statusReport: statusreport.New(),
	}
}
