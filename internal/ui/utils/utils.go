package utils

import (
	"fdps/internal/constants"
	"fmt"
)

func BuildHelp(help map[string]string) map[string]string {
	m := make(map[string]string)
	for k, v := range help {
		fk := constants.HelpStyleKey.Render(k)
		fv := constants.HelpStyleKey.Render(v)
		m[fk] = fv
	}

	return m
}

func HelpMapToList(help map[string]string) []string {
	var l []string
	for k, v := range help {
		lv := fmt.Sprintf("%s %s", k, v)
		l = append(l, lv)
	}

	return l
}
