package ui

import "github.com/charmbracelet/lipgloss"

var (
	LabelStyle = lipgloss.NewStyle().
			Width(14).
			PaddingLeft(2).
			Foreground(lipgloss.Color("#B2B9BF"))

	ValueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#C0CAF5"))

	SuccessStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#11F087"))
	ErrorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0D38"))
	WarningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F08911"))
	MutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#777777"))
)
