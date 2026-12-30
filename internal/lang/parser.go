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

func (p *parser) Parse() (Expr, error) {
	return p.expression()
}

func (p *parser) expression() (Expr, error) {
	e, eqErr := p.equality()
	if eqErr != nil {
		return nil, eqErr
	}

	consErr := p.consume(LexemeSemicolon)
	if consErr != nil {
		return nil, consErr
	}

	return e, nil
}

func (p *parser) equality() (Expr, error) {
	expr, err := p.comparison()
	if err != nil {
		return nil, err
	}

	for p.match(LexemeEqualEqual, LexemeBangEqual) {
		operator := p.previous()
		right, err := p.comparison()
		if err != nil {
			return nil, err
		}

		expr = Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr, nil
}

func (p *parser) comparison() (Expr, error) {
	expr, err := p.term()
	if err != nil {
		return nil, err
	}

	for p.match(LexemeGreaterThanOrEqual, LexemeGreaterThan, LexemeLessThanOrEqual, LexemeLessThan) {
		operator := p.previous()
		right, err := p.term()
		if err != nil {
			return nil, err
		}

		expr = Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr, nil
}

func (p *parser) term() (Expr, error) {
	expr, err := p.factor()
	if err != nil {
		return nil, err
	}

	for p.match(LexemeDash, LexemePlus) {
		operator := p.previous()
		right, err := p.factor()
		if err != nil {
			return nil, err
		}

		expr = Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr, nil
}

func (p *parser) factor() (Expr, error) {
	expr, err := p.unary()
	if err != nil {
		return nil, err
	}

	for p.match(LexemeForwardSlash, LexemeStar) {
		operator := p.previous()
		right, err := p.unary()
		if err != nil {
			return nil, err
		}

		expr = Binary{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr, nil
}

func (p *parser) unary() (Expr, error) {
	if p.match(LexemeDash, LexemeBang) {
		operator := p.previous()
		right, err := p.unary()
		if err != nil {
			return nil, err
		}

		return Unary{
			Operator: operator,
			Right:    right,
		}, nil
	}

	return p.primary()
}

func (p *parser) primary() (Expr, error) {
	if p.match(LexemeFalse) {
		return Literal{Value: Bool(false)}, nil
	}
	if p.match(LexemeTrue) {
		return Literal{Value: Bool(true)}, nil
	}
	if p.match(LexemeNil) {
		return Literal{Value: Nil{}}, nil
	}
	if p.match(LexemeString) {
		return Literal{Value: String(p.previous().Text)}, nil
	}

	if p.match(LexemeNumber) {
		val, _ := strconv.ParseFloat(p.previous().Text, 32)
		return Literal{Value: Number(val)}, nil
	}

	if p.match(LexemeLeftParen) {
		expr, exprErr := p.expression()
		if exprErr != nil {
			return nil, exprErr
		}

		consErr := p.consume(LexemeRightParen)
		if consErr != nil {
			return nil, consErr
		}

		return Grouping{Expression: expr}, nil
	}

	return nil, fmt.Errorf("did not expect %s as a primary", p.peek().LexemeType)
}

func (p *parser) consume(lt LexemeType) error {
	if !p.match(lt) {
		return fmt.Errorf("didn't find `%s` where expected", lt)
	}

	return nil
}
