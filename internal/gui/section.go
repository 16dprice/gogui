package gui

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type SectionDirection int

const (
	SectionDirectionVertical   SectionDirection = iota
	SectionDirectionHorizontal SectionDirection = 1
)

type Section struct {
	BaseGUIElement

	InnerPadding    int32
	BackgroundColor color.RGBA
	Direction       SectionDirection
	Children        []GUIElement

	currentTopLeftX int32
	currentTopLeftY int32
	currentWidth    int32
	currentHeight   int32
}

func (s *Section) Update(
	x, y, width, height int32,
) {
	s.currentTopLeftX = x
	s.currentTopLeftY = y
	s.currentWidth = width
	s.currentHeight = height

	totalAvailableHeight := height - 2*s.InnerPadding
	totalAvailableWidth := width - 2*s.InnerPadding

	if s.Direction == SectionDirectionVertical {
		heightPerChild := float32(totalAvailableHeight) / float32(len(s.Children))

		for idx, child := range s.Children {
			child.Update(
				x+s.InnerPadding,
				y+int32(idx*int(heightPerChild))+s.InnerPadding,
				totalAvailableWidth,
				int32(heightPerChild),
			)
		}
	} else {
		widthPerChild := float32(totalAvailableWidth) / float32(len(s.Children))

		for idx, child := range s.Children {
			child.Update(
				x+int32(idx*int(widthPerChild))+s.InnerPadding,
				y+s.InnerPadding,
				int32(widthPerChild),
				totalAvailableHeight,
			)
		}
	}
}

func (s *Section) Draw() {
	rl.DrawRectangle(
		s.currentTopLeftX, s.currentTopLeftY,
		s.currentWidth, s.currentHeight,
		s.BackgroundColor,
	)

	for _, c := range s.Children {
		c.Draw()
	}
}
