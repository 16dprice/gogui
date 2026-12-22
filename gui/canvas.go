package gui

import (
	"fmt"
	"image/color"
	"strings"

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

func (s *Section) Draw(x, y, width, height int32) {
	rl.DrawRectangle(
		x, y,
		width, height,
		s.BackgroundColor,
	)

	totalAvailableHeight := height - 2*s.InnerPadding
	totalAvailableWidth := width - 2*s.InnerPadding

	if s.Direction == SectionDirectionVertical {
		heightPerChild := float32(totalAvailableHeight) / float32(len(s.Children))

		for idx, child := range s.Children {
			child.Draw(
				x+s.InnerPadding,
				y+int32(idx*int(heightPerChild))+s.InnerPadding,
				totalAvailableWidth,
				int32(heightPerChild),
			)
		}
	} else {
		widthPerChild := float32(totalAvailableWidth) / float32(len(s.Children))

		for idx, child := range s.Children {
			child.Draw(
				x+int32(idx*int(widthPerChild))+s.InnerPadding,
				y+s.InnerPadding,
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
	BackgroundColor color.RGBA
	OnClick         func(b *Button)
}

func (b *Button) Draw(x, y, width, height int32) {
	buttonRec := rl.NewRectangle(float32(x), float32(y), float32(width), float32(height))
	rl.DrawRectangleRec(buttonRec, b.BackgroundColor)

	if isClicked(buttonRec) {
		b.OnClick(b)
	}
}

type TextInput struct {
	InnerPadding    int32
	BackgroundColor color.RGBA
	Text            string
	FontSize        int32
	TextColor       color.RGBA
}

func (ti *TextInput) Draw(x, y, width, height int32) {
	textInputRec := rl.NewRectangle(float32(x), float32(y), float32(width), float32(height))
	rl.DrawRectangleRec(textInputRec, ti.BackgroundColor)

	rl.DrawText(
		ti.Text,
		x+ti.InnerPadding, y+ti.InnerPadding,
		ti.FontSize, ti.TextColor,
	)
}

func doThing(
	text string,
	fontSize int32,
) {
	splits := strings.SplitAfter(text, " ")
	fmt.Printf("%v\n", splits)
	rl.MeasureText(text, fontSize)
}
