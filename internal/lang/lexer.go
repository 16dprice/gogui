package lang

import (
	"fmt"
	"strings"
)

type LexemeType int

const (
	LexemeNumber     LexemeType = iota
	LexemeIdentifier LexemeType = 1
	LexemeString     LexemeType = 2

	LexemeAnd LexemeType = 3
	LexemeOr  LexemeType = 4

	LexemePlus         LexemeType = 5
	LexemeDash         LexemeType = 6
	LexemeForwardSlash LexemeType = 7
	LexemeStar         LexemeType = 8

	LexemeFalse              LexemeType = 9
	LexemeTrue               LexemeType = 10
	LexemeNil                LexemeType = 11
	LexemeEqual              LexemeType = 12
	LexemeEqualEqual         LexemeType = 13
	LexemeBang               LexemeType = 14
	LexemeBangEqual          LexemeType = 15
	LexemeGreaterThanOrEqual LexemeType = 16
	LexemeGreaterThan        LexemeType = 17
	LexemeLessThanOrEqual    LexemeType = 18
	LexemeLessThan           LexemeType = 19
	LexemeLeftParen          LexemeType = 20
	LexemeRightParen         LexemeType = 21

	LexemeSemicolon LexemeType = 22
	LexemeEOF       LexemeType = 23
	LexemeError     LexemeType = 24
)

func (lt LexemeType) String() string {
	switch lt {
	case LexemeNumber:
		return "(LT)Number"
	case LexemeIdentifier:
		return "(LT)Identifier"
	case LexemeString:
		return "(LT)String"
	case LexemeAnd:
		return "(LT)And"
	case LexemeOr:
		return "(LT)Or"
	case LexemePlus:
		return "(LT)Plus"
	case LexemeDash:
		return "(LT)Dash"
	case LexemeForwardSlash:
		return "(LT)ForwardSlash"
	case LexemeStar:
		return "(LT)Star"
	case LexemeFalse:
		return "(LT)False"
	case LexemeTrue:
		return "(LT)True"
	case LexemeNil:
		return "(LT)Nil"
	case LexemeEqual:
		return "(LT)Equal"
	case LexemeEqualEqual:
		return "(LT)EqualEqual"
	case LexemeBang:
		return "(LT)Bang"
	case LexemeBangEqual:
		return "(LT)BangEqual"
	case LexemeGreaterThanOrEqual:
		return "(LT)GreaterThanOrEqual"
	case LexemeGreaterThan:
		return "(LT)GreaterThan"
	case LexemeLessThanOrEqual:
		return "(LT)LessThanOrEqual"
	case LexemeLessThan:
		return "(LT)LessThan"
	case LexemeLeftParen:
		return "(LT)LeftParen"
	case LexemeRightParen:
		return "(LT)RightParen"
	case LexemeSemicolon:
		return "(LT)Semicolon"
	case LexemeEOF:
		return "(LT)EOF"
	case LexemeError:
		return "(LT)Error"
	default:
		panic(fmt.Sprintf("Missing lexeme string for %d", lt))
	}
}

func (lt LexemeType) DebugString() string {
	switch lt {
	case LexemeNumber:
		return "(LT)Number\t\t"
	case LexemeIdentifier:
		return "(LT)Identifier\t\t"
	case LexemeString:
		return "(LT)String\t\t"
	case LexemeAnd:
		return "(LT)And\t\t\t"
	case LexemeOr:
		return "(LT)Or\t\t\t"
	case LexemePlus:
		return "(LT)Plus\t\t"
	case LexemeDash:
		return "(LT)Dash\t\t"
	case LexemeForwardSlash:
		return "(LT)ForwardSlash\t"
	case LexemeStar:
		return "(LT)Star\t\t"
	case LexemeFalse:
		return "(LT)False\t\t"
	case LexemeTrue:
		return "(LT)True\t\t"
	case LexemeNil:
		return "(LT)Nil\t\t\t"
	case LexemeEqual:
		return "(LT)Equal\t\t"
	case LexemeEqualEqual:
		return "(LT)EqualEqual\t\t"
	case LexemeBang:
		return "(LT)Bang\t\t"
	case LexemeBangEqual:
		return "(LT)BangEqual\t\t"
	case LexemeGreaterThanOrEqual:
		return "(LT)GreaterThanOrEqual\t"
	case LexemeGreaterThan:
		return "(LT)GreaterThan\t\t"
	case LexemeLessThanOrEqual:
		return "(LT)LessThanOrEqual\t"
	case LexemeLessThan:
		return "(LT)LessThan\t\t"
	case LexemeLeftParen:
		return "(LT)LeftParen\t\t"
	case LexemeRightParen:
		return "(LT)RightParen\t\t"
	case LexemeSemicolon:
		return "(LT)Semicolon\t\t"
	case LexemeEOF:
		return "(LT)EOF\t\t\t"
	case LexemeError:
		return "(LT)Error\t\t"
	default:
		panic(fmt.Sprintf("Missing lexeme string for %d", lt))
	}
}

type Lexeme struct {
	LexemeType     LexemeType
	Text           string
	Line           int
	StartPosInLine int
	EndPosInLine   int

	StartPos int
	EndPos   int
}

type Lexer struct {
	source   *string
	startPos int
	curPos   int
	line     int
}

func NewLexer(source *string) Lexer {
	return Lexer{
		source:   source,
		startPos: 0,
		curPos:   0,
		line:     0,
	}
}

func isAlpha(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_'
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func (l *Lexer) NextLexeme() Lexeme {
	l.skipWhitespace()

	l.startPos = l.curPos

	if l.isAtEnd() {
		return l.makeLexeme(LexemeEOF)
	}

	r := l.advance()

	if isAlpha(r) {
		return l.identifier()
	}
	if isDigit(r) {
		return l.number()
	}

	switch r {
	case '"':
		return l.string()
	case ';':
		return l.makeLexeme(LexemeSemicolon)
	case '+':
		return l.makeLexeme(LexemePlus)
	case '-':
		return l.makeLexeme(LexemeDash)
	case '*':
		return l.makeLexeme(LexemeStar)
	case '/':
		return l.makeLexeme(LexemeForwardSlash)
	case '=':
		if l.matchRune('=') {
			return l.makeLexeme(LexemeEqualEqual)
		} else {
			return l.makeLexeme(LexemeEqual)
		}
	case '(':
		return l.makeLexeme(LexemeLeftParen)
	case ')':
		return l.makeLexeme(LexemeRightParen)
	case '!':
		if l.matchRune('=') {
			return l.makeLexeme(LexemeBangEqual)
		} else {
			return l.makeLexeme(LexemeBang)
		}
	case '>':
		if l.matchRune('=') {
			return l.makeLexeme(LexemeGreaterThanOrEqual)
		} else {
			return l.makeLexeme(LexemeGreaterThan)
		}
	case '<':
		if l.matchRune('=') {
			return l.makeLexeme(LexemeLessThanOrEqual)
		} else {
			return l.makeLexeme(LexemeLessThan)
		}
	default:
		return l.makeLexeme(LexemeError)
	}
}

func (l *Lexer) isAtEnd() bool {
	return l.curPos == len(*l.source)
}

func (l *Lexer) matchRune(r rune) bool {
	if l.isAtEnd() {
		return false
	}
	if l.peek() != r {
		return false
	}

	l.curPos += 1
	return true
}

func (l *Lexer) peek() rune {
	if l.isAtEnd() {
		return '\x00'
	}
	return []rune(*l.source)[l.curPos]
}

func (l *Lexer) peekNext() rune {
	if l.isAtEnd() {
		return '\x00'
	}
	if l.curPos+1 == len(*l.source) {
		return '\x00'
	}

	return []rune(*l.source)[l.curPos+1]
}

func (l *Lexer) advance() rune {
	l.curPos += 1
	return []rune(*l.source)[l.curPos-1]
}

func (l *Lexer) skipWhitespace() {
loop:
	for !l.isAtEnd() {
		r := l.peek()

		switch r {
		case ' ', '\r', '\t':
			l.advance()
		case '\n':
			l.line += 1
			l.advance()
		case '/':
			switch l.peekNext() {
			case '/':
				for l.peek() != '\n' && !l.isAtEnd() {
					l.advance()
				}
			default:
				break loop
			}
		default:
			break loop
		}
	}
}

func (l *Lexer) makeLexeme(lexemeType LexemeType) Lexeme {
	lines := strings.Split(*l.source, "\n")

	startPosInLine := l.startPos
	for _, l := range lines[:l.line] {
		startPosInLine -= len(l + "\n")
	}
	endPosInLine := startPosInLine + (l.curPos - l.startPos)

	text := (*l.source)[l.startPos:l.curPos]
	if lexemeType == LexemeString {
		text = (*l.source)[(l.startPos + 1):(l.curPos - 1)]
	}

	return Lexeme{
		LexemeType:     lexemeType,
		Text:           text,
		Line:           l.line,
		StartPosInLine: startPosInLine,
		EndPosInLine:   endPosInLine,

		StartPos: l.startPos,
		EndPos:   l.curPos,
	}
}

func (l *Lexer) identifier() Lexeme {
	for isAlpha(l.peek()) || isDigit(l.peek()) {
		l.advance()
	}
	return l.makeLexeme(l.identifierType())
}

func (l *Lexer) getLexemeText() string {
	return (*l.source)[l.startPos:l.curPos]
}

func (l *Lexer) identifierType() LexemeType {
	text := l.getLexemeText()

	switch text {
	case "true":
		return LexemeTrue
	case "false":
		return LexemeFalse
	case "nil":
		return LexemeNil
	case "and":
		return LexemeAnd
	case "or":
		return LexemeOr
	}

	return LexemeIdentifier
}

func (l *Lexer) number() Lexeme {
	for isDigit(l.peek()) {
		l.advance()
	}

	if l.peek() == '.' {
		next := l.peekNext()
		if isDigit(next) {
			l.advance()
			for isDigit(l.peek()) {
				l.advance()
			}
		}
	}

	return l.makeLexeme(LexemeNumber)
}

func (l *Lexer) string() Lexeme {
	for {
		if l.isAtEnd() {
			return l.makeLexeme(LexemeError)
		}

		r := l.peek()
		if r != '"' {
			l.advance()
		} else {
			break
		}
	}

	l.advance()
	return l.makeLexeme(LexemeString)
}
