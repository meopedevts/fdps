package internal

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	pdfapi "github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	pdfmodel "github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type PdfScanner struct {
	baseDir           string
	searchDirectories []string
	targetFolder      string
	allowedExtensions map[string]bool
	msgChan           chan tea.Msg
}

func NewPdfScanner(baseDir string, searchDirectories []string, msgChan chan tea.Msg) *PdfScanner {
	return &PdfScanner{
		baseDir:           baseDir,
		searchDirectories: searchDirectories,
		targetFolder:      "COMPROVANTE",
		allowedExtensions: map[string]bool{
			".pdf":  true,
			".jpeg": true,
			".jpg":  true,
			".png":  true,
		},
		msgChan: msgChan,
	}
}

func (s *PdfScanner) FindProofs() ([]*ProofOfPayment, error) {
	var foundProofs []*ProofOfPayment
	var err error

	for _, baseDir := range s.searchDirectories {
		parts := strings.Split(baseDir, "/")
		dir := parts[len(parts)-1]

		s.msgChan <- LogMessage{Text: fmt.Sprintf("🔍 Buscando comprovantes em: %s", dir)}

		isTargetFolder := false
		err = filepath.WalkDir(baseDir, func(path string, d fs.DirEntry, err error) error {
			ext := strings.ToLower(filepath.Ext(d.Name()))

			if !d.IsDir() {
				s.msgChan <- ProcessingUpdateMsg{
					TotalFiles: len(foundProofs),
				}
				if !s.allowedExtensions[ext] {
					return nil
				}
			}

			if isTargetFolder {
				if d.IsDir() && !strings.Contains(d.Name(), s.targetFolder) {
					isTargetFolder = false
					return nil
				}

				if s.allowedExtensions[ext] {
					foundProofs = append(foundProofs, NewProofOfPayment(path, d.Name()))
				}
				return nil
			}

			if d.IsDir() && strings.Contains(d.Name(), s.targetFolder) {
				isTargetFolder = true
			}

			return nil
		})
	}

	return foundProofs, err
}

func (s *PdfScanner) ProcessProofs(employeeNames []string, foundProofs []*ProofOfPayment) ([]*ProofOfPayment, error) {
	nameRegexes := make(map[string][]*regexp.Regexp)
	for _, employeeName := range employeeNames {
		nameParts := strings.Fields(strings.TrimSpace(employeeName))

		s.msgChan <- LogMessage{Text: fmt.Sprintf("🔍 Preparando regex para: %s", employeeName)}

		var regexes []*regexp.Regexp
		for _, part := range nameParts {
			if part != "" {
				s.msgChan <- LogMessage{Text: fmt.Sprintf("🔍 Adicionando parte da regex: %s", part)}
				regexes = append(regexes, regexp.MustCompile(fmt.Sprintf("(?i)%s", regexp.QuoteMeta(part))))
			}
		}
		nameRegexes[employeeName] = regexes
		s.msgChan <- LogMessage{Text: fmt.Sprintf("✅ Regex preparada para: %s", employeeName)}
	}

	conf := pdfmodel.NewDefaultConfiguration()
	conf.Cmd = pdfmodel.EXTRACTCONTENT

	totalProofs := len(foundProofs)
	jobs := make(chan int)
	results := make(chan *ProofOfPayment)
	workers := min(runtime.NumCPU()*4, 32)

	for i := 0; i < workers; i++ {
		go func() {
			for j := range jobs {
				proof := foundProofs[j]
				results <- s.processSingleProof(j, totalProofs, proof, nameRegexes, conf)
			}
		}()
	}

	go func() {
		for i := range foundProofs {
			jobs <- i
		}
		close(jobs)
	}()

	var matchedProofs []*ProofOfPayment
	for range foundProofs {
		p := <-results
		if p != nil {
			matchedProofs = append(matchedProofs, p)
		}
	}

	return matchedProofs, nil
}

func (s *PdfScanner) processSingleProof(i, total int, proof *ProofOfPayment, nameRegexes map[string][]*regexp.Regexp, conf *pdfmodel.Configuration) *ProofOfPayment {
	if s.msgChan != nil {
		s.msgChan <- ProgressMessage{
			CurrentFile:    proof.Name,
			ProcessedFiles: i,
			TotalFiles:     total,
		}
	}

	s.msgChan <- LogMessage{
		Text: fmt.Sprintf("🔍 Processando: %s", proof.Name),
	}

	f, err := os.Open(proof.Path)
	defer f.Close()
	if err != nil {
		if s.msgChan != nil {
			s.msgChan <- LogMessage{
				Text: fmt.Sprintf("⚠️  Erro ao abrir %s: %v", proof.Name, err),
			}
		}
		return nil
	}

	ctx, err := pdfapi.ReadAndValidate(f, conf)
	if err != nil {
		if s.msgChan != nil {
			s.msgChan <- LogMessage{
				Text: fmt.Sprintf("⚠️  Erro ao ler %s: %v", proof.Name, err),
			}
		}
		return nil
	}

	pageSelection, err := pdfapi.PagesForPageSelection(ctx.PageCount, nil, true, true)
	if err != nil {
		if s.msgChan != nil {
			s.msgChan <- LogMessage{
				Text: fmt.Sprintf("⚠️  Erro ao obter páginas de %s: %v", proof.Name, err),
			}
		}
		return nil
	}

	var matchedNames []string
	for pageNum, shouldProcess := range pageSelection {
		if !shouldProcess {
			continue
		}

		pageContent, err := pdfcpu.ExtractPageContent(ctx, pageNum)

		if err != nil {
			if s.msgChan != nil {
				s.msgChan <- LogMessage{
					Text: fmt.Sprintf("⚠️  Erro ao ler  %s verifique o manualmente em: %s", proof.Name, proof.Path),
				}
			}
			continue
		}

		contentBytes, err := io.ReadAll(pageContent)
		if err != nil {
			continue
		}

		content := string(contentBytes)

		for employeeName, regexes := range nameRegexes {
			if len(regexes) == 0 {
				continue
			}

			if !regexes[0].MatchString(content) {
				continue
			}

			if len(regexes) == 1 {
				proof.AddPage(employeeName, strconv.Itoa(pageNum))
				continue
			}

			matchCount := 1
			for j := 1; j < len(regexes); j++ {
				if regexes[j].MatchString(content) {
					matchCount++
				}
			}

			if matchCount >= (len(regexes)+1)/2 {
				proof.AddPage(employeeName, strconv.Itoa(pageNum))
				matchedNames = append(matchedNames, employeeName)
			}
		}
	}

	if !proof.HasPages() {
		return nil
	}

	if s.msgChan != nil {
		s.msgChan <- FileMatchedMessage{
			FilePath: proof.Path,
			Names:    matchedNames,
		}
	}

	return proof
}

func (s *PdfScanner) ExtractProof(proof *ProofOfPayment, matchedName string, dstFolder string) error {
	dstFile := filepath.Join(dstFolder, proof.Name)

	if s.msgChan != nil {
		s.msgChan <- LogMessage{
			Text: fmt.Sprintf("📥 Extraindo: %s", proof.Name),
		}
	}

	err := pdfapi.TrimFile(proof.Path, dstFile, proof.GetPages(matchedName), nil)
	if err != nil {
		if s.msgChan != nil {
			s.msgChan <- LogMessage{
				Text: fmt.Sprintf("⚠️  Erro ao extrair %s: %v", proof.Name, err),
			}
		}
		return err
	}

	return nil
}
