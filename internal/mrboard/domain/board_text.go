package domain

import "strings"

func textList(_ []string, rows [][]string) string {
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, "- "+strings.Join(row, " · "))
	}
	return strings.Join(lines, "\n")
}
