package lang

import "fmt"

type interpreter struct{}

func NewInterpreter() interpreter {
	return interpreter{}
}

func (i interpreter) Interpret(expr Expr) Value {
	return i.evaluate(expr)
}

func (i interpreter) evaluate(expr Expr) Value {
	return Accept(expr, i)
}

type binaryOpConfig struct {
	numberFunc func(l Number, r Number) Value
	boolFunc   func(l Bool, r Bool) Value
}

func (i interpreter) binaryOperation(
	left Value,
	right Value,
	operator Lexeme,
	opConfig binaryOpConfig,
) Value {
	numL, numlok := left.(Number)
	if numlok {
		numR, numrok := right.(Number)
		if !numrok {
			panic(fmt.Sprintf("expected number on RHS for operator %s, got %T instead", operator.LexemeType, right))
		}

		if opConfig.numberFunc == nil {
			panic(fmt.Sprintf("got numbers on LHS and RHS but no number func for operator %s was given", operator.LexemeType))
		}

		return opConfig.numberFunc(numL, numR)
	}

	boolL, boollok := left.(Bool)
	if boollok {
		boolR, boolrok := right.(Bool)
		if !boolrok {
			panic(fmt.Sprintf("expected boolean on RHS for operator %s, got %T instead", operator.LexemeType, right))
		}

		if opConfig.boolFunc == nil {
			panic(fmt.Sprintf("got booleans on LHS and RHS but no bool func for operator %s was given", operator.LexemeType))
		}

		return opConfig.boolFunc(boolL, boolR)
	}

	panic(fmt.Sprintf("no way to interpret binary operation %s with types %T (LHS) and %T (RHS)", operator.Text, left, right))
}

func (i interpreter) VisitBinaryExpr(expr Binary) Value {
	left := Accept(expr.Left, i)
	right := Accept(expr.Right, i)

	// TODO: these should support string operations as well
	switch expr.Operator.LexemeType {
	case LexemePlus:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l Number, r Number) Value { return l + r },
			},
		)
	case LexemeDash:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l Number, r Number) Value { return l - r },
			},
		)
	case LexemeForwardSlash:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l Number, r Number) Value { return l / r },
			},
		)
	case LexemeStar:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l Number, r Number) Value { return l * r },
			},
		)
	case LexemeEqualEqual:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l Number, r Number) Value { return Bool(l == r) },
				boolFunc:   func(l Bool, r Bool) Value { return Bool(l == r) },
			},
		)
	case LexemeBangEqual:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l Number, r Number) Value { return Bool(l != r) },
				boolFunc:   func(l Bool, r Bool) Value { return Bool(l != r) },
			},
		)
	case LexemeGreaterThanOrEqual:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l Number, r Number) Value { return Bool(l >= r) },
			},
		)
	case LexemeGreaterThan:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l Number, r Number) Value { return Bool(l > r) },
			},
		)
	case LexemeLessThanOrEqual:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l Number, r Number) Value { return Bool(l <= r) },
			},
		)
	case LexemeLessThan:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l Number, r Number) Value { return Bool(l < r) },
			},
		)
	default:
		panic("unreachable")
	}
}

func (i interpreter) VisitGroupingExpr(expr Grouping) Value {
	return Accept(expr.Expression, i)
}

func (i interpreter) VisitLiteralExpr(expr Literal) Value {
	return expr.Value
}

func (i interpreter) VisitUnaryExpr(expr Unary) Value {
	switch expr.Operator.LexemeType {
	case LexemeDash:
		right := Accept(expr.Right, i)
		r, rok := right.(Number)

		if !rok {
			panic(fmt.Sprintf("unary operator %s needs a number, got %T", expr.Operator.Text, right))
		}

		return -1.0 * r
	case LexemeBang:
		right := Accept(expr.Right, i)
		r, rok := right.(Bool)

		if !rok {
			panic(fmt.Sprintf("unary operator %s needs a number, got %T", expr.Operator.Text, right))
		}

		return !r
	default:
		panic("unreachable")
	}
}
