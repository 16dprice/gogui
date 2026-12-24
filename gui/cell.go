package gui

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Cell struct {
	BackgroundColor color.RGBA

	currentTopLeftX int32
	currentTopLeftY int32
	currentWidth    int32
	currentHeight   int32
}

func (c *Cell) getDrawRec() rl.Rectangle {
	return rl.NewRectangle(
		float32(c.currentTopLeftX),
		float32(c.currentTopLeftY),
		float32(c.currentWidth),
		float32(c.currentHeight),
	)
}

func (c *Cell) Update(
	x, y, width, height int32,
) {
}

func (c *Cell) Draw() {
	cellRec := c.getDrawRec()
	rl.DrawRectangleRec(cellRec, c.BackgroundColor)
}
