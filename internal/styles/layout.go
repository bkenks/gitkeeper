package styles

import (
	"charm.land/lipgloss/v2"
	"github.com/bkenks/gitkeeper/internal/constants"
)

// ContentSize is the space a screen has to draw in: the window minus
// DocStyle's frame, the app's footer, and reservedRows the screen keeps for
// itself. Both dimensions are at least 1.
func ContentSize(reservedRows int) (width, height int) {
	x, y := DocStyle.GetFrameSize()
	return sizeIn(x, y, reservedRows)
}

// FullContentSize is ContentSize for a screen rendered in FullDocStyle: it
// gives up none of DocStyle's vertical margin, so it only subtracts
// FullDocStyle's frame, the app's footer, and reservedRows from the window.
// Both dimensions are at least 1.
func FullContentSize(reservedRows int) (width, height int) {
	x, y := FullDocStyle.GetFrameSize()
	return sizeIn(x, y, reservedRows)
}

func sizeIn(x, y, reservedRows int) (width, height int) {
	width = max(constants.WindowSize.Width-x, 1)
	height = max(constants.WindowSize.Height-y-constants.FooterReservedLines-reservedRows, 1)
	return width, height
}

// RenderDialog draws content in a bordered box centered in the content area.
func RenderDialog(content string) string {
	width, height := ContentSize(0)
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, DialogStyle.Render(content))
}

// ProgressBarWidth fits a progress bar into width, leaving room for its label.
func ProgressBarWidth(width int) int {
	return min(max(width-24, 10), 40)
}
