package gui

import (
	"image/color"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Cell struct {
	BaseGUIElement

	InnerPadding    int32
	BackgroundColor color.RGBA
	Font            rl.Font
	FontSize        int32
	TextColor       color.RGBA
	CursorColor     color.RGBA
	Outlined        bool
	OutlineColor    color.RGBA

	TextLines       []string
	isFocused       bool
	currentTopLeftX int32
	currentTopLeftY int32
	currentWidth    int32
	currentHeight   int32
	cursorCol       int32
	cursorLine      int32
}

func (c *Cell) getInputRec() rl.Rectangle {
	return rl.NewRectangle(
		float32(c.currentTopLeftX),
		float32(c.currentTopLeftY),
		float32(c.currentWidth),
		float32(c.currentHeight),
	)
}

func (c *Cell) getOutlineRec() rl.Rectangle {
	return rl.NewRectangle(
		float32(c.currentTopLeftX)-1,
		float32(c.currentTopLeftY)-1,
		float32(c.currentWidth)+2,
		float32(c.currentHeight)+2,
	)
}

func (c *Cell) Update(
	x, y, width, height int32,
) {
	c.currentTopLeftX = x
	c.currentTopLeftY = y
	c.currentWidth = width
	c.currentHeight = height

	if isClicked(c.getInputRec()) {
		c.isFocused = true
	} else if isAnythingClicked() {
		c.isFocused = false
	}

	if isMouseOverRec(c.getInputRec()) {
		rl.SetMouseCursor(rl.MouseCursorIBeam)
	}

	if c.isFocused {
		key := rl.GetCharPressed()
		for key > 0 {
			if key >= 32 && key <= 125 {
				currentLine := c.TextLines[c.cursorLine]
				c.TextLines[c.cursorLine] = currentLine[:c.cursorCol] + string(key) + currentLine[c.cursorCol:]

				c.cursorCol += 1
			}
			key = rl.GetCharPressed()
		}

		if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
			currentLine := c.TextLines[c.cursorLine]
			if len(currentLine) == 0 {
				if len(c.TextLines) > 1 {
					c.TextLines = slices.Delete(c.TextLines, int(c.cursorLine), int(c.cursorLine+1))
					c.cursorLine = max(0, c.cursorLine-1)
					c.cursorCol = int32(len(c.TextLines[c.cursorLine]))
				}
			} else {
				c.TextLines[c.cursorLine] = currentLine[:c.cursorCol-1] + currentLine[c.cursorCol:]
				c.cursorCol -= 1
			}
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressedRepeat(rl.KeyEnter) {
			currentLine := c.TextLines[c.cursorLine]

			c.TextLines[c.cursorLine] = currentLine[:c.cursorCol]
			c.TextLines = slices.Insert(c.TextLines, int(c.cursorLine)+1, currentLine[c.cursorCol:])

			c.cursorLine += 1
			c.cursorCol = 0
		}
		if rl.IsKeyPressed(rl.KeyTab) || rl.IsKeyPressedRepeat(rl.KeyTab) {
			currentLine := c.TextLines[c.cursorLine]
			c.TextLines[c.cursorLine] = currentLine[:c.cursorCol] + "\t" + currentLine[c.cursorCol:]

			c.cursorCol += 1
		}

		if rl.IsKeyPressed(rl.KeyLeft) || rl.IsKeyPressedRepeat(rl.KeyLeft) {
			if c.cursorCol > 0 {
				c.cursorCol -= 1
			} else if c.cursorLine > 0 {
				c.cursorLine -= 1
				c.cursorCol = int32(len(c.TextLines[c.cursorLine]))
			}
		}
		if rl.IsKeyPressed(rl.KeyRight) || rl.IsKeyPressedRepeat(rl.KeyRight) {
			currentLine := c.TextLines[c.cursorLine]
			if c.cursorCol < int32(len(currentLine)) {
				c.cursorCol += 1
			} else if c.cursorLine < int32(len(c.TextLines))-1 {
				c.cursorLine += 1
				c.cursorCol = 0
			}
		}
		if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressedRepeat(rl.KeyDown) {
			if c.cursorLine < int32(len(c.TextLines))-1 {
				c.cursorLine += 1
				c.cursorCol = min(c.cursorCol, int32(len(c.TextLines[c.cursorLine])))
			}
		}
		if rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressedRepeat(rl.KeyUp) {
			if c.cursorLine > 0 {
				c.cursorLine -= 1
				c.cursorCol = min(c.cursorCol, int32(len(c.TextLines[c.cursorLine])))
			}
		}
	}
}

func (c *Cell) Draw() {
	c.drawOutline()
	c.drawInputRec()
	c.drawText()
}

func (c *Cell) drawOutline() {
	if c.Outlined {
		rl.DrawRectangleRec(c.getOutlineRec(), c.OutlineColor)
	}
}

func (c *Cell) drawInputRec() {
	rl.DrawRectangleRec(c.getInputRec(), c.BackgroundColor)
}

func (c *Cell) drawText() {
	var heightOffset int32 = c.InnerPadding

	for i, t := range c.TextLines {
		var cursorCol *int32 = nil
		if i == int(c.cursorLine) && c.isFocused {
			cursorCol = &c.cursorCol
		}

		cellLine := cellLine{
			text:           t,
			font:           c.Font,
			fontSize:       c.FontSize,
			availableWidth: c.currentWidth - 2*c.InnerPadding,
			x:              float32(c.currentTopLeftX + c.InnerPadding),
			y:              float32(c.currentTopLeftY + heightOffset),
			textColor:      c.TextColor,
			cursorCol:      cursorCol,
			cursorColor:    c.CursorColor,
		}
		cellLineDrawResult := cellLine.draw()
		heightOffset += int32(cellLineDrawResult.drawnHeight)
	}
}

type cellLine struct {
	text           string // text is presumed to belong exactly to one line (e.g. no `\n` chars)
	font           rl.Font
	fontSize       int32
	availableWidth int32
	x              float32
	y              float32
	textColor      color.RGBA
	cursorCol      *int32
	cursorColor    color.RGBA
}

func (cl *cellLine) draw() struct {
	drawnWidth  float32
	drawnHeight float32
} {
	if len(cl.text) == 0 {
		if cl.cursorCol != nil {
			rl.DrawRectangle(
				int32(cl.x), int32(cl.y),
				2, cl.fontSize,
				cl.cursorColor,
			)
		}
		return struct {
			drawnWidth  float32
			drawnHeight float32
		}{
			drawnWidth:  0,
			drawnHeight: float32(cl.fontSize),
		}
	}

	spacing := float32(cl.fontSize) / 10
	var maxWidth float32 = 0
	var totalHeight float32 = 0
	var totalCharsRendered int = 0
	var cursorRendered bool = false

	candidates := wordWrapCandidates(cl.text)
	wordWrapLines := wordWrapLines(candidates, cl.availableWidth, cl.font, float32(cl.fontSize), spacing)

	for _, l := range wordWrapLines {
		textSize := rl.MeasureTextEx(cl.font, l, float32(cl.fontSize), spacing)

		rl.DrawTextEx(
			cl.font,
			l,
			rl.Vector2{X: cl.x, Y: cl.y + totalHeight},
			float32(cl.fontSize),
			spacing,
			cl.textColor,
		)

		if cl.cursorCol != nil && !cursorRendered {
			totalCharsRendered += len(l)
			if totalCharsRendered >= int(*cl.cursorCol) {
				var cursorText string = ""

				if int(*cl.cursorCol) > len(l) {
					cursorText = l[:int(*cl.cursorCol)-(totalCharsRendered-len(l))]
				} else {
					cursorText = l[:int(*cl.cursorCol)]
				}

				textSize := rl.MeasureTextEx(cl.font, cursorText, float32(cl.fontSize), spacing)

				rl.DrawRectangle(
					int32(cl.x+textSize.X), int32(cl.y+totalHeight),
					2, cl.fontSize,
					cl.cursorColor,
				)

				cursorRendered = true
			}
		}

		maxWidth = max(maxWidth, textSize.X)
		totalHeight += textSize.Y
	}

	return struct {
		drawnWidth  float32
		drawnHeight float32
	}{
		drawnWidth:  maxWidth,
		drawnHeight: totalHeight,
	}
}
