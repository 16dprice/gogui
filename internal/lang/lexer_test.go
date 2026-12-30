package lang

import (
	"fmt"
	"testing"
)

const tabWidth = 8

func visualWidthWithTab(s string, tabWidth int) int {
	col := 0

	for _, r := range s {
		if r == '\t' {
			col += tabWidth - (col % tabWidth)
		} else {
			col += 1
		}
	}

	return col
}

func TestLexemeTypeDebugString(t *testing.T) {
	lexemeTypes := []LexemeType{
		LexemeNumber,
		LexemeIdentifier,
		LexemeString,
		LexemeAnd,
		LexemeOr,
		LexemePlus,
		LexemeDash,
		LexemeForwardSlash,
		LexemeStar,
		LexemeFalse,
		LexemeTrue,
		LexemeNil,
		LexemeEqual,
		LexemeEqualEqual,
		LexemeBang,
		LexemeBangEqual,
		LexemeGreaterThanOrEqual,
		LexemeGreaterThan,
		LexemeLessThanOrEqual,
		LexemeLessThan,
		LexemeLeftParen,
		LexemeRightParen,
		LexemeSemicolon,
		LexemeEOF,
		LexemeError,
	}

	largestStringLength := 0
	largestLexemeType := lexemeTypes[0]
	for _, lt := range lexemeTypes {
		if visualWidthWithTab(lt.DebugString(), tabWidth) > largestStringLength {
			largestLexemeType = lt
			largestStringLength = visualWidthWithTab(lt.DebugString(), tabWidth)
		}
	}

	for _, lt := range lexemeTypes {
		t.Run(fmt.Sprintf("length of %s is consistent", lt.DebugString()), func(t *testing.T) {
			if visualWidthWithTab(lt.DebugString(), tabWidth) < largestStringLength {
				t.Errorf(
					"Length of `%s` is %d and should be %d. Referencing `%s`",
					lt,
					visualWidthWithTab(lt.DebugString(), tabWidth),
					largestStringLength,
					largestLexemeType,
				)
			}
		})
	}
}
