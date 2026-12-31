package gui

import (
	"fmt"
	"image/color"

	"project2/internal/gui/theme"
	"project2/internal/lang"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Cell struct {
	BaseGUIElement

	innerPadding int32
	font         rl.Font
	fontSize     int32

	textLines []string

	isFocused       bool
	currentTopLeftX int32
	currentTopLeftY int32
	currentWidth    int32
	currentHeight   int32
	cursorCol       int32
	cursorLine      int32

	textLinesLexemes []lang.Lexeme

	lastCellEvaluationResult *lang.Value

	parserError      *error
	interpreterError *error
}

func NewCell(
	innerPadding int32,
	font rl.Font,
	fontSize int32,
) Cell {
	return Cell{
		innerPadding: innerPadding,
		font:         font,
		fontSize:     fontSize,

		textLines: []string{""},
	}
}

func (c *Cell) getInputRec() rl.Rectangle {
	return rl.NewRectangle(
		float32(c.currentTopLeftX),
		float32(c.currentTopLeftY),
		float32(c.currentWidth),
		float32(c.currentHeight/2),
	)
}

const inputOutputDividerHeight float32 = 4.0

func (c *Cell) getInputOutputDivider() rl.Rectangle {
	return rl.NewRectangle(
		float32(c.currentTopLeftX),
		float32(c.currentTopLeftY)+float32(c.currentHeight/2),
		float32(c.currentWidth),
		inputOutputDividerHeight,
	)
}

func (c *Cell) getOutputRec() rl.Rectangle {
	return rl.NewRectangle(
		float32(c.currentTopLeftX),
		float32(c.currentTopLeftY)+float32(c.currentHeight/2)+inputOutputDividerHeight,
		float32(c.currentWidth),
		float32(c.currentHeight)-float32(c.currentHeight/2)-inputOutputDividerHeight,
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

func (c *Cell) getTextLinesLexemes() []lang.Lexeme {
	source := strings.Join(c.textLines, "\n")
	lexer := lang.NewLexer(&source)
	lexemes := []lang.Lexeme{}

	for {
		lexeme := lexer.NextLexeme()
		lexemes = append(lexemes, lexeme)

		if lexeme.LexemeType == lang.LexemeEOF {
			return lexemes
		}
	}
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
				currentLine := c.textLines[c.cursorLine]
				c.textLines[c.cursorLine] = currentLine[:c.cursorCol] + string(key) + currentLine[c.cursorCol:]

				c.cursorCol += 1
			}
			key = rl.GetCharPressed()
		}

		if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
			if c.cursorCol == 0 {
				if c.cursorLine > 0 {
					previousLine := c.textLines[c.cursorLine-1]
					c.textLines[c.cursorLine-1] += c.textLines[c.cursorLine]
					c.textLines = slices.Delete(c.textLines, int(c.cursorLine), int(c.cursorLine+1))

					c.cursorCol = int32(len(previousLine))
					c.cursorLine -= 1
				}
			} else {
				currentLine := c.textLines[c.cursorLine]
				if len(currentLine) == 0 {
					if len(c.textLines) > 1 {
						c.textLines = slices.Delete(c.textLines, int(c.cursorLine), int(c.cursorLine+1))
						c.cursorLine = max(0, c.cursorLine-1)
						c.cursorCol = int32(len(c.textLines[c.cursorLine]))
					}
				} else {
					c.textLines[c.cursorLine] = currentLine[:c.cursorCol-1] + currentLine[c.cursorCol:]
					c.cursorCol -= 1
				}
			}
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressedRepeat(rl.KeyEnter) {
			if rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) {
				c.evaluateCell()
			} else {
				currentLine := c.textLines[c.cursorLine]

				c.textLines[c.cursorLine] = currentLine[:c.cursorCol]
				c.textLines = slices.Insert(c.textLines, int(c.cursorLine)+1, currentLine[c.cursorCol:])

				c.cursorLine += 1
				c.cursorCol = 0
			}
		}
		if rl.IsKeyPressed(rl.KeyTab) || rl.IsKeyPressedRepeat(rl.KeyTab) {
			currentLine := c.textLines[c.cursorLine]
			c.textLines[c.cursorLine] = currentLine[:c.cursorCol] + "\t" + currentLine[c.cursorCol:]

			c.cursorCol += 1
		}

		if rl.IsKeyPressed(rl.KeyLeft) || rl.IsKeyPressedRepeat(rl.KeyLeft) {
			if c.cursorCol > 0 {
				c.cursorCol -= 1
			} else if c.cursorLine > 0 {
				c.cursorLine -= 1
				c.cursorCol = int32(len(c.textLines[c.cursorLine]))
			}
		}
		if rl.IsKeyPressed(rl.KeyRight) || rl.IsKeyPressedRepeat(rl.KeyRight) {
			currentLine := c.textLines[c.cursorLine]
			if c.cursorCol < int32(len(currentLine)) {
				c.cursorCol += 1
			} else if c.cursorLine < int32(len(c.textLines))-1 {
				c.cursorLine += 1
				c.cursorCol = 0
			}
		}
		if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressedRepeat(rl.KeyDown) {
			if c.cursorLine < int32(len(c.textLines))-1 {
				c.cursorLine += 1
				c.cursorCol = min(c.cursorCol, int32(len(c.textLines[c.cursorLine])))
			}
		}
		if rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressedRepeat(rl.KeyUp) {
			if c.cursorLine > 0 {
				c.cursorLine -= 1
				c.cursorCol = min(c.cursorCol, int32(len(c.textLines[c.cursorLine])))
			}
		}

		if rl.IsKeyPressed(rl.KeyEnd) || rl.IsKeyPressedRepeat(rl.KeyEnd) {
			c.cursorCol = int32(len(c.textLines[c.cursorLine]))
		}
		if rl.IsKeyPressed(rl.KeyHome) || rl.IsKeyPressedRepeat(rl.KeyHome) {
			c.cursorCol = 0
		}
	}

	c.textLinesLexemes = c.getTextLinesLexemes()
}

func (c *Cell) evaluateCell() {
	parser := lang.NewParser(c.getTextLinesLexemes())
	expression, parseErr := parser.Parse()
	// TODO: errors should go in the cell somewhere, not on the console
	if parseErr != nil {
		fmt.Printf("%+v\n", parseErr)
		c.parserError = &parseErr
		return
	} else {
		c.parserError = nil
	}

	interpreter := lang.NewInterpreter()
	value, interpretErr := interpreter.Interpret(expression)
	if interpretErr != nil {
		fmt.Printf("%+v\n", interpretErr)
		c.interpreterError = &interpretErr
		return
	} else {
		c.interpreterError = nil
	}

	c.lastCellEvaluationResult = &value
}

func (c *Cell) Draw() {
	c.drawOutline()
	c.drawInputRec()
	c.drawText()
	c.drawInputOutputDividerRec()
	c.drawOutputRec()
}

func (c *Cell) drawOutline() {
	rl.DrawRectangleRec(c.getOutlineRec(), theme.GetGlobalTheme().Surface0)
}

func (c *Cell) drawInputRec() {
	rl.DrawRectangleRec(c.getInputRec(), theme.GetGlobalTheme().BackgroundPane)
}

func (c *Cell) drawText() {
	var heightOffset int32 = c.innerPadding

	for currentLineIdx, t := range c.textLines {
		var cursorCol *int32 = nil
		if currentLineIdx == int(c.cursorLine) && c.isFocused {
			cursorCol = &c.cursorCol
		}

		lineLexemes := []lang.Lexeme{}
		for _, l := range c.textLinesLexemes {
			if l.Line == currentLineIdx {
				lineLexemes = append(lineLexemes, l)
			}
		}

		cellLine := cellLine{
			text:           t,
			font:           c.font,
			fontSize:       c.fontSize,
			availableWidth: c.currentWidth - 2*c.innerPadding,
			x:              float32(c.currentTopLeftX + c.innerPadding),
			y:              float32(c.currentTopLeftY + heightOffset),
			cursorCol:      cursorCol,
			lineLexemes:    lineLexemes,
		}
		cellLineDrawResult := cellLine.draw()
		heightOffset += int32(cellLineDrawResult.drawnHeight)
	}
}

func (c *Cell) drawInputOutputDividerRec() {
	rl.DrawRectangleRec(c.getInputOutputDivider(), theme.GetGlobalTheme().Surface0)
}

func (c *Cell) drawOutputRec() {
	rl.DrawRectangleRec(c.getOutputRec(), theme.GetGlobalTheme().BackgroundPane)

	if c.parserError != nil {
		rl.DrawTextEx(
			c.font,
			fmt.Sprintf("%+v", *c.parserError),
			rl.Vector2{
				X: float32(c.currentTopLeftX) + float32(c.innerPadding),
				Y: float32(c.currentTopLeftY) + float32(c.currentHeight/2) + inputOutputDividerHeight + float32(c.innerPadding),
			},
			float32(c.fontSize),
			float32(c.fontSize)/10,
			theme.GetGlobalTheme().BodyCopy,
		)
		return
	}

	if c.interpreterError != nil {
		rl.DrawTextEx(
			c.font,
			fmt.Sprintf("%+v", *c.interpreterError),
			rl.Vector2{
				X: float32(c.currentTopLeftX) + float32(c.innerPadding),
				Y: float32(c.currentTopLeftY) + float32(c.currentHeight/2) + inputOutputDividerHeight + float32(c.innerPadding),
			},
			float32(c.fontSize),
			float32(c.fontSize)/10,
			theme.GetGlobalTheme().BodyCopy,
		)
		return
	}

	if c.lastCellEvaluationResult == nil {
		return
	}

	rl.DrawTextEx(
		c.font,
		fmt.Sprintf("%v", *c.lastCellEvaluationResult),
		rl.Vector2{
			X: float32(c.currentTopLeftX) + float32(c.innerPadding),
			Y: float32(c.currentTopLeftY) + float32(c.currentHeight/2) + inputOutputDividerHeight + float32(c.innerPadding),
		},
		float32(c.fontSize),
		float32(c.fontSize)/10,
		theme.GetGlobalTheme().BodyCopy,
	)
}

type cellLine struct {
	text           string // text is presumed to belong exactly to one line (e.g. no `\n` chars)
	font           rl.Font
	fontSize       int32
	availableWidth int32
	x              float32
	y              float32
	cursorCol      *int32
	lineLexemes    []lang.Lexeme
}

func (cl *cellLine) draw() struct {
	drawnHeight float32
} {
	if len(cl.text) == 0 {
		if cl.cursorCol != nil {
			rl.DrawRectangle(
				int32(cl.x), int32(cl.y),
				2, cl.fontSize,
				theme.GetGlobalTheme().Cursor,
			)
		}
		return struct{ drawnHeight float32 }{drawnHeight: float32(cl.fontSize)}
	}

	spacing := float32(cl.fontSize) / 10
	var totalHeight float32 = 0
	var totalCharsRendered int = 0
	var cursorRendered bool = false

	candidates := wordWrapCandidates(cl.text)
	wordWrapLines := wordWrapLines(candidates, cl.availableWidth, cl.font, float32(cl.fontSize), spacing)

	for _, l := range wordWrapLines {
		// technically the function that actually draws the text should probably decide what
		// the text size is, but this works for now
		textSize := rl.MeasureTextEx(cl.font, l, float32(cl.fontSize), spacing)

		cl.drawTextWithLexemeStyles(
			l,
			rl.Vector2{X: cl.x, Y: cl.y + totalHeight},
			spacing,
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
					theme.GetGlobalTheme().Cursor,
				)

				cursorRendered = true
			}
		}

		totalHeight += textSize.Y
	}

	return struct{ drawnHeight float32 }{drawnHeight: totalHeight}
}

// useful text drawing reference https://www.raylib.com/examples/text/loader.html?name=text_inline_styling
func (cl *cellLine) drawTextWithLexemeStyles(
	text string, position rl.Vector2, spacing float32,
) {
	scaleFactor := cl.fontSize / cl.font.BaseSize
	var textWidth float32 = 0
	for i, r := range text {
		glyphInfo := rl.GetGlyphInfo(cl.font, r)
		var increaseX float32 = 0
		if glyphInfo.AdvanceX == 0 {
			increaseX = cl.font.Recs.Width*float32(scaleFactor) + spacing
		} else {
			increaseX = float32(glyphInfo.AdvanceX*scaleFactor) + spacing
		}

		runeLexemeType := lang.LexemeError
		for _, l := range cl.lineLexemes {
			if i >= l.StartPosInLine && i < l.EndPosInLine {
				runeLexemeType = l.LexemeType
			}
		}

		globalTheme := theme.GetGlobalTheme()
		var runeColor color.RGBA
		switch runeLexemeType {
		case lang.LexemeNumber:
			runeColor = globalTheme.Constants
		case lang.LexemeIdentifier:
			runeColor = globalTheme.BodyCopy
		case lang.LexemeAnd:
			runeColor = globalTheme.Keyword
		default:
			runeColor = globalTheme.Error
		}

		rl.DrawTextEx(
			cl.font,
			string(r),
			rl.Vector2{
				X: position.X + textWidth,
				Y: position.Y,
			},
			float32(cl.fontSize),
			spacing,
			runeColor,
		)

		textWidth += increaseX
	}
}
