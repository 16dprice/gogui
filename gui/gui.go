package gui

import (
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// This is used as a way to compile-time check that a given type listed in this
// array is actually a GUIElement. That is, if you create a new struct that you
// want to make sure is type-compatible as a GUIElement, you can add it to this
// and the compiler will enforce that the struct actually is a GUIElement.
//
//lint:ignore U1000 compile-time-check-helper
var guiElementCheck []GUIElement = []GUIElement{
	&BaseGUIElement{},
	&Section{},
	&Button{},
	&TextInput{},
	&Cell{},
}

type GUIElement interface {
	Update(x, y, width, height int32)
	Draw()
}

type BaseGUIElement struct{}

func (g *BaseGUIElement) Update(x, y, width, height int32) {}

func (g *BaseGUIElement) Draw() {}

func isMouseOverRec(rec rl.Rectangle) bool {
	mouse := rl.GetMousePosition()
	return rl.CheckCollisionPointRec(mouse, rec)
}

func isClicked(rec rl.Rectangle) bool {
	mouse := rl.GetMousePosition()
	if rl.CheckCollisionPointRec(mouse, rec) {
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			return true
		}
	}

	return false
}

func isAnythingClicked() bool {
	return rl.IsMouseButtonPressed(rl.MouseLeftButton)
}

// This function returns the lines that should be rendered.
// This function assumes that each candidate is not longer
// than the width that is given.
func wordWrapLines(
	candidates []string,
	width int32,
	font rl.Font,
	fontSize float32,
	spacing float32,
) []string {
	lines := []string{""}
	currentLineIdx := 0

	for _, c := range candidates {
		nextLine := lines[currentLineIdx] + c
		nextLineWidth := rl.MeasureTextEx(font, nextLine, fontSize, spacing)

		// If the line plus the candidate is longer than our allowed width, put it
		// on a new line. Else, the current line gets updated with the candidate.
		if nextLineWidth.X > float32(width) {
			currentLineIdx += 1
			lines = append(lines, c)
		} else {
			lines[currentLineIdx] = nextLine
		}
	}

	return lines
}

// This function will return an array of strings
// where each string in the array is determined to
// a place where a wrap can happen.
func wordWrapCandidates(
	text string,
) []string {
	splits := strings.SplitAfter(text, " ")
	return splits
}
