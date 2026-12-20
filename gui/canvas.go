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

func NewSection(
	innerPadding int32,
	backgroundColor color.RGBA,
	direction SectionDirection,
	children []GUIElement,
) *Section {
	return &Section{
		InnerPadding:    innerPadding,
		BackgroundColor: backgroundColor,
		Direction:       direction,
		Children:        children,
	}
}

// TODO: add some way for Canvas to track generic children (e.g. buttons, sections, etc)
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

type Button struct {
	InnerPadding    int32
	BackgroundColor color.RGBA
}

func (b *Button) Draw(x, y, width, height int32) {
	half := float32(b.InnerPadding) / 2
	rl.DrawRectangle(
		x+int32(half), y+int32(half),
		width, height,
		b.BackgroundColor,
	)
}
