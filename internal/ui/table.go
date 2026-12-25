package ui

import (
	"fmt"
	"github.com/charmbracelet/x/ansi"

	"github.com/charmbracelet/lipgloss"
)

var (
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("212"))

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1)

	SubtleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))
)

func PrintHeader(text string) {
	fmt.Println()
	fmt.Println(TitleStyle.Render(text))
}

func Truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	return ansi.Truncate(s, max, "…")
}
