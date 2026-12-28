package lang

import "strconv"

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
	for _, lt := range lexemeTypes {
		if p.check(lt) {
			p.advance()
			return true
		}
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
	return p.equality()
}

func (p *parser) equality() Expr {
	expr := p.comparison()

	for p.match(LexemeAnd) { // TODO: this should be double_equal and bang_equal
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

	for p.match(LexemeAnd) { // TODO: this should be >, >=, <, <=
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
	if p.match(LexemeDash) { // TODO: this should also have bang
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
	if p.match(LexemeAnd) { // TODO: `false`
		return Literal{Value: 123}
	}
	if p.match(LexemeAnd) { // TODO: `true`
		return Literal{Value: 123}
	}
	if p.match(LexemeAnd) { // TODO: `nil`
		return Literal{Value: 123}
	}

	if p.match(LexemeNumber) {
		val, _ := strconv.ParseFloat(p.previous().Text, 32)
		return Literal{Value: float32(val)}
	}

	if p.match(LexemeAnd) { // TODO: left paren
		expr := p.expression()
		// TODO: consume right paren and report error if it's not there
		return Grouping{Expression: expr}
	}

	panic("oh no")
}
