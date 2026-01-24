package cmd

import (
	"context"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/urfave/cli/v3"

	"fdps/internal"
)

func Run() {
	app := &cli.Command{
		Name:        "fdps",
		Description: "Extrator de dados de arquivos PDF.",
		Action:      runApp,
	}

	err := app.Run(context.Background(), os.Args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runApp(_ context.Context, _ *cli.Command) error {
	// Cria o programa Bubble Tea
	p := tea.NewProgram(
		internal.InitialModel(),
		tea.WithAltScreen(),       // Usa tela alternativa (limpa ao sair)
		tea.WithMouseCellMotion(), // Habilita mouse
	)

	// Executa o programa
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao executar: %v\n", err)
		return err
	}

	return nil
}
