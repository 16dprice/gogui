package lang

import (
	"fmt"
	"slices"
	"strconv"
)

type parser struct {
	lexemes []Lexeme
	current int
}

func NewParser(lexemes []Lexeme) parser {
	return parser{
		lexemes: lexemes,
		current: 0,
	}
}

// Helper Funcs

func (p *parser) match(lexemeTypes ...LexemeType) bool {
	if slices.ContainsFunc(lexemeTypes, p.check) {
		p.advance()
		return true
	}

	return false
}

func (p *parser) check(lexemeType LexemeType) bool {
	if p.isAtEnd() {
		return false
	}
	return p.peek().LexemeType == lexemeType
}

func (p *parser) advance() Lexeme {
	if !p.isAtEnd() {
		p.current++
	}
	return p.previous()
}

func (p *parser) peek() Lexeme {
	return p.lexemes[p.current]
}

func (p *parser) previous() Lexeme {
	return p.lexemes[p.current-1]
}

func (p *parser) isAtEnd() bool {
	return p.peek().LexemeType == LexemeEOF
}

// Expression Parsing

func (p *parser) Parse() Expr {
	return p.expression()
}

func (p *parser) expression() Expr {
	e := p.equality()
	p.consume(LexemeSemicolon)

	return e
}

func (p *parser) equality() Expr {
	expr := p.comparison()

	for p.match(LexemeEqualEqual, LexemeBangEqual) {
		operator := p.previous()
		right := p.comparison()
		expr = Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *parser) comparison() Expr {
	expr := p.term()

	for p.match(LexemeGreaterThanOrEqual, LexemeGreaterThan, LexemeLessThanOrEqual, LexemeLessThan) {
		operator := p.previous()
		right := p.term()
		expr = Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *parser) term() Expr {
	expr := p.factor()

	for p.match(LexemeDash, LexemePlus) {
		operator := p.previous()
		right := p.factor()
		expr = Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *parser) factor() Expr {
	expr := p.unary()

	for p.match(LexemeForwardSlash, LexemeStar) {
		operator := p.previous()
		right := p.unary()
		expr = Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *parser) unary() Expr {
	if p.match(LexemeDash, LexemeBang) {
		operator := p.previous()
		right := p.unary()
		return Unary{
			Operator: operator,
			Right:    right,
		}
	}

	return p.primary()
}

func (p *parser) primary() Expr {
	if p.match(LexemeFalse) {
		return Literal{Value: Bool(false)}
	}
	if p.match(LexemeTrue) {
		return Literal{Value: Bool(true)}
	}
	if p.match(LexemeNil) {
		return Literal{Value: Nil{}}
	}
	if p.match(LexemeString) {
		return Literal{Value: String(p.previous().Text)}
	}

	if p.match(LexemeNumber) {
		val, _ := strconv.ParseFloat(p.previous().Text, 32)
		return Literal{Value: Number(val)}
	}

	if p.match(LexemeLeftParen) {
		expr := p.expression()
		p.consume(LexemeRightParen)
		return Grouping{Expression: expr}
	}

	panic("unreachable code")
}

func (p *parser) consume(lt LexemeType) {
	if !p.match(lt) {
		panic(fmt.Sprintf("didn't find `%s` where expected", lt))
	}
}
