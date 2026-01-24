package internal

type ProofOfPayment struct {
	Path         string
	Name         string
	pages        []string
	matchedNames map[string][]string
}

func NewProofOfPayment(path, name string) *ProofOfPayment {
	return &ProofOfPayment{
		Path:         path,
		Name:         name,
		pages:        []string{},
		matchedNames: map[string][]string{},
	}
}

func (p *ProofOfPayment) AddPage(name, page string) {
	p.matchedNames[name] = append(p.matchedNames[name], page)
}

func (p *ProofOfPayment) GetPages(matchedName string) []string {
	return p.matchedNames[matchedName]
}

func (p *ProofOfPayment) HasPages() bool {
	return len(p.matchedNames) > 0
}
