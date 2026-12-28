package styles

import (
	"image/color"

	"charm.land/bubbles/v2/help"
	"charm.land/lipgloss/v2"
	colorful "github.com/lucasb-eyer/go-colorful"
)

// The colors and every style built from them are set by Apply, which init runs
// with the default palette; rebuildStyles is their one definition.
var (
	Main        color.Color
	OnMain      color.Color
	MainText    color.Color
	Accent      color.Color
	AccentMuted color.Color
	Text        color.Color
	Muted       color.Color
	Subdued     color.Color
	Faint       color.Color
	Surface     color.Color
	OnSurface   color.Color

	DocStyle = lipgloss.NewStyle().Margin(3, 1)

	// FullDocStyle frames full-bleed screens the same way DocStyle does
	// horizontally but with no vertical margin, so their content spans the
	// terminal edge to edge. The clone screen's URL textarea uses this.
	FullDocStyle = lipgloss.NewStyle().Margin(0, 1)

	MenuTitle lipgloss.Style

	ButtonStyle      = lipgloss.NewStyle().Padding(0, 2).Margin(0, 1)
	SelectedButton   lipgloss.Style
	UnselectedButton lipgloss.Style

	DialogStyle         lipgloss.Style
	DialogTitleStyle    lipgloss.Style
	DialogSubtitleStyle = lipgloss.NewStyle().MarginBottom(1)
	DialogRepoPath      lipgloss.Style

	ToastIdleStyle  = lipgloss.NewStyle().Padding(0, 1)
	ToastInfoStyle  lipgloss.Style
	ToastErrorStyle lipgloss.Style

	// Help is the shared bubbles/help renderer, so key hints outside the lists
	// match the ones the lists render themselves.
	Help help.Model
)

// newHelpModel builds a help.Model styled from the current palette. Rebuilt by
// rebuildStyles so a palette change re-colors it.
func newHelpModel() help.Model {
	h := help.New()
	h.Styles = help.DefaultStyles(IsDark)
	key := lipgloss.NewStyle().Foreground(Faint)
	desc := lipgloss.NewStyle().Foreground(Subdued)
	h.Styles.ShortKey = key
	h.Styles.FullKey = key
	h.Styles.ShortDesc = desc
	h.Styles.FullDesc = desc
	h.Styles.ShortSeparator = key
	h.Styles.FullSeparator = key
	return h
}

// Subtle renders muted secondary text (input labels, hints). It's a function
// so it reads the current palette after styles.Apply changes it.
func Subtle(s string) string { return lipgloss.NewStyle().Foreground(Muted).Render(s) }

// RenderToast renders the footer toast at the given opacity (0..1), blending its
// text color toward the terminal background so it can fade in and out. width is
// the full footer width.
func RenderToast(msg string, isError bool, opacity float64, width int) string {
	style, text := ToastInfoStyle, Subdued
	if isError {
		style, text = ToastErrorStyle, Accent
	}
	if opacity < 1 {
		background := mustHex("#e4e4e4")
		if IsDark {
			background = mustHex("#1c1c1c")
		}
		to, _ := colorful.MakeColor(text)
		style = style.Foreground(lipgloss.Color(background.BlendLab(to, opacity).Clamped().Hex()))
	}
	return style.Width(width).Render(msg)
}
