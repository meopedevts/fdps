package internal

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

func ProcessPDFs(names, searchDirectories []string, baseDir string, msgChan chan tea.Msg) {
	msgChan <- ProcessingStartedMessage{}

	scan := NewPdfScanner(baseDir, searchDirectories, msgChan)
	foundProofs, err := scan.FindProofs()
	if err != nil {
		msgChan <- LogMessage{Text: fmt.Sprintf("❌ Erro ao buscar comprovantes: %v", err)}
		msgChan <- ProcessingFinishedMessage{Success: false, Error: err}
		return
	}

	totalProofs := len(foundProofs)
	msgChan <- LogMessage{Text: fmt.Sprintf("📊 %d comprovantes encontrados", totalProofs)}

	msgChan <- ProgressMessage{
		CurrentFile:    "",
		ProcessedFiles: 0,
		TotalFiles:     totalProofs,
	}

	if totalProofs == 0 {
		msgChan <- LogMessage{Text: "⚠️  Nenhum comprovante encontrado no diretório"}
		msgChan <- ProcessingFinishedMessage{Success: true, Error: nil}
		return
	}

	msgChan <- LogMessage{Text: fmt.Sprintf("👀 Buscando por: %s", joinNames(names))}
	matchedProofs, err := scan.ProcessProofs(names, foundProofs)
	if err != nil {
		msgChan <- LogMessage{Text: fmt.Sprintf("❌ Erro ao processar comprovantes: %v", err)}
		msgChan <- ProcessingFinishedMessage{Success: false, Error: err}
		return
	}

	msgChan <- ProgressMessage{
		CurrentFile:    "",
		ProcessedFiles: totalProofs,
		TotalFiles:     totalProofs,
	}

	matchedCount := len(matchedProofs)
	msgChan <- LogMessage{Text: fmt.Sprintf("✅ %d comprovantes com colaboraboradores encontrados", matchedCount)}

	hasFolder := make(map[string]bool)
	if matchedCount > 0 {
		for _, proof := range matchedProofs {
			for _, name := range names {
				if len(proof.GetPages(name)) == 0 {
					continue
				}

				folderName := fmt.Sprintf("Comprovantes %s", name)
				dstFolder := filepath.Join(baseDir, folderName)

				if !hasFolder[name] {
					msgChan <- LogMessage{Text: fmt.Sprintf("📁 Criando pasta: %s", folderName)}

					err = os.MkdirAll(dstFolder, 0755)
					if err != nil {
						msgChan <- LogMessage{Text: fmt.Sprintf("❌ Erro ao criar pasta %s", folderName)}
						continue
					}
				}
				hasFolder[name] = true

				err = scan.ExtractProof(proof, name, dstFolder)
				if err != nil {
					msgChan <- LogMessage{Text: fmt.Sprintf("❌ Erro ao extrair comprovantes de %s: %v", name, err)}
					continue
				}
			}
		}
	} else {
		msgChan <- LogMessage{Text: "⚠️  Nenhum comprovante encontrado com os nomes informados"}
	}

	for _, name := range names {
		if !hasFolder[name] {
			msgChan <- LogMessage{Text: fmt.Sprintf("⚠️  Nenhum comprovante para: %s", name)}
		}
	}

	msgChan <- LogMessage{Text: "✅ Processamento concluído com sucesso!"}
	msgChan <- ProcessingFinishedMessage{Success: true, Error: nil}
}

func joinNames(names []string) string {
	if len(names) == 0 {
		return ""
	}
	if len(names) == 1 {
		return names[0]
	}
	if len(names) == 2 {
		return names[0] + " e " + names[1]
	}
	result := ""
	for i, name := range names {
		if i == len(names)-1 {
			result += " e " + name
		} else if i == 0 {
			result = name
		} else {
			result += ", " + name
		}
	}
	return result
}
