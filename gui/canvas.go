package gui

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type GUIElement interface {
	Draw(x, y, width, height int32)
}

type SectionDirection int

const (
	SectionDirectionVertical   SectionDirection = iota
	SectionDirectionHorizontal SectionDirection = 1
)

type Section struct {
	InnerPadding    int32
	BackgroundColor color.RGBA
	Direction       SectionDirection
	Children        []GUIElement
}

// TODO: add some way for Section to track generic children (e.g. buttons, sections, etc)
func (s *Section) Draw(x, y, width, height int32) {
	rl.DrawRectangle(
		x, y,
		width, height,
		s.BackgroundColor,
	)

	totalAvailableHeight := height - s.InnerPadding
	totalAvailableWidth := width - s.InnerPadding

	if s.Direction == SectionDirectionVertical {
		heightPerChild := float32(totalAvailableHeight) / float32(len(s.Children))

		for idx, child := range s.Children {
			child.Draw(
				x+s.InnerPadding/2,
				y+int32(idx*int(heightPerChild))+s.InnerPadding/2,
				totalAvailableWidth,
				int32(heightPerChild),
			)
		}
	} else {
		widthPerChild := float32(totalAvailableWidth) / float32(len(s.Children))

		for idx, child := range s.Children {
			child.Draw(
				x+int32(idx*int(widthPerChild))+s.InnerPadding/2,
				y+s.InnerPadding/2,
				int32(widthPerChild),
				totalAvailableHeight,
			)
		}
	}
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

type Button struct {
	InnerPadding    int32
	BackgroundColor color.RGBA
	OnClick         func(b *Button)
}

func (b *Button) Draw(x, y, width, height int32) {
	half := float32(b.InnerPadding) / 2
	buttonRec := rl.NewRectangle(float32(x)+half, float32(y)+half, float32(width), float32(height))
	rl.DrawRectangleRec(buttonRec, b.BackgroundColor)

	if isClicked(buttonRec) {
		b.OnClick(b)
	}
}
