package gui

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Button struct {
	BaseGUIElement

	// TODO: Figure out how to get button color to use theme instead of passing it in
	// Maybe `New` functions that are something like `NewSuccessButton` or something
	// like that?
	BackgroundColor color.RGBA
	OnClick         func(b *Button)

	currentTopLeftX int32
	currentTopLeftY int32
	currentWidth    int32
	currentHeight   int32
}

func (b *Button) Update(
	x, y, width, height int32,
) {
	b.currentTopLeftX = x
	b.currentTopLeftY = y
	b.currentWidth = width
	b.currentHeight = height

	buttonRec := rl.NewRectangle(float32(b.currentTopLeftX), float32(b.currentTopLeftY), float32(b.currentWidth), float32(b.currentHeight))
	if isClicked(buttonRec) {
		b.OnClick(b)
	}
}

func (b *Button) Draw() {
	buttonRec := rl.NewRectangle(float32(b.currentTopLeftX), float32(b.currentTopLeftY), float32(b.currentWidth), float32(b.currentHeight))
	rl.DrawRectangleRec(buttonRec, b.BackgroundColor)
}
