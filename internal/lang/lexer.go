package lang

import (
	"fmt"
	"strings"
)

type LexemeType int

const (
	LexemeNumber     LexemeType = iota
	LexemeIdentifier LexemeType = 1

	LexemeAnd LexemeType = 2

	LexemeEOF   LexemeType = 3
	LexemeError LexemeType = 4
)

func (lt LexemeType) String() string {
	switch lt {
	case LexemeNumber:
		return "(LT)Number\t"
	case LexemeIdentifier:
		return "(LT)Identifier\t"
	case LexemeAnd:
		return "(LT)And\t\t"
	case LexemeEOF:
		return "(LT)EOF\t\t"
	case LexemeError:
		return "(LT)Error\t"
	default:
		panic(fmt.Sprintf("Missing lexeme string for %d", lt))
	}
}

type Lexeme struct {
	LexemeType     LexemeType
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

	// TODO eventually this should just be exhaustive and return an error token
	return l.makeLexeme(LexemeError)
}

func (l *Lexer) isAtEnd() bool {
	return l.curPos == len(*l.source)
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

	return Lexeme{
		LexemeType:     lexemeType,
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
	if l.getLexemeText() == "and" {
		return LexemeAnd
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
