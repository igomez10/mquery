package ui

import (
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/ignacio/mquery/internal/domain"
)

var (
	ColorPrimary   = lipgloss.Color("#7C3AED")
	ColorSecondary = lipgloss.Color("#A78BFA")
	ColorAccent    = lipgloss.Color("#34D399")
	ColorError     = lipgloss.Color("#F87171")
	ColorMuted     = lipgloss.Color("#6B7280")
	ColorBg        = lipgloss.Color("#1E1E2E")
	ColorText      = lipgloss.Color("#CDD6F4")
	ColorSurface   = lipgloss.Color("#313244")

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			PaddingLeft(1)

	BreadcrumbStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			PaddingLeft(1)

	BreadcrumbSepStyle = lipgloss.NewStyle().
				Foreground(ColorMuted)

	StatusBarStyle = lipgloss.NewStyle().
			Foreground(ColorAccent).
			PaddingLeft(1)

	HelpBarStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			PaddingLeft(1)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorError).
			Bold(true).
			PaddingLeft(1)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorAccent).
			PaddingLeft(1)

	SpinnerStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary)
)

func Theme() *huh.Theme {
	t := huh.ThemeDracula()

	t.Focused.Title = t.Focused.Title.Foreground(ColorPrimary).Bold(true)
	t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(ColorAccent)
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(ColorAccent)
	t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(ColorAccent)

	t.Blurred.Title = t.Blurred.Title.Foreground(ColorMuted)

	return t
}

func RenderBreadcrumb(db, collection string, index *domain.IndexMeta) string {
	parts := []string{"mquery"}
	if db != "" {
		parts = append(parts, db)
	}
	if collection != "" {
		parts = append(parts, collection)
	}
	if index != nil {
		parts = append(parts, index.Name)
	}

	sep := BreadcrumbSepStyle.Render(" > ")
	styled := make([]string, len(parts))
	for i, p := range parts {
		if i == len(parts)-1 {
			styled[i] = BreadcrumbStyle.Bold(true).Render(p)
		} else {
			styled[i] = BreadcrumbStyle.Render(p)
		}
	}
	return strings.Join(styled, sep)
}
