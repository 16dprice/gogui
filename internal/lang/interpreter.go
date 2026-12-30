package lang

import "fmt"

type interpreter struct{}

func NewInterpreter() interpreter {
	return interpreter{}
}

func (i interpreter) Interpret(expr Expr) (Value, error) {
	return i.evaluate(expr)
}

func (i interpreter) evaluate(expr Expr) (Value, error) {
	return Accept(expr, i)
}

type binaryOpConfig struct {
	numberFunc func(l, r Number) Value
	boolFunc   func(l, r Bool) Value
	stringFunc func(l, r String) Value
}

func (i interpreter) binaryOperation(
	left, right Value,
	operator Lexeme,
	opConfig binaryOpConfig,
) (Value, error) {
	numL, numlok := left.(Number)
	if numlok {
		numR, numrok := right.(Number)
		if !numrok {
			return nil, fmt.Errorf("expected number on RHS for operator %s, got %T instead", operator.LexemeType, right)
		}

		if opConfig.numberFunc == nil {
			return nil, fmt.Errorf("got numbers on LHS and RHS but no number func for operator %s was given", operator.LexemeType)
		}

		return opConfig.numberFunc(numL, numR), nil
	}

	boolL, boollok := left.(Bool)
	if boollok {
		boolR, boolrok := right.(Bool)
		if !boolrok {
			return nil, fmt.Errorf("expected boolean on RHS for operator %s, got %T instead", operator.LexemeType, right)
		}

		if opConfig.boolFunc == nil {
			return nil, fmt.Errorf("got booleans on LHS and RHS but no bool func for operator %s was given", operator.LexemeType)
		}

		return opConfig.boolFunc(boolL, boolR), nil
	}

	stringL, stringlok := left.(String)
	if stringlok {
		stringR, stringrok := right.(String)
		if !stringrok {
			return nil, fmt.Errorf("expected string on RHS for operator %s, got %T instead", operator.LexemeType, right)
		}

		if opConfig.stringFunc == nil {
			return nil, fmt.Errorf("got strings on LHS and RHS but no string func for operator %s was given", operator.LexemeType)
		}

		return opConfig.stringFunc(stringL, stringR), nil
	}

	return nil, fmt.Errorf("no way to interpret binary operation %s with types %T (LHS) and %T (RHS)", operator.Text, left, right)
}

func (i interpreter) VisitBinaryExpr(expr Binary) (Value, error) {
	left, leftErr := Accept(expr.Left, i)
	if leftErr != nil {
		return nil, leftErr
	}
	right, rightErr := Accept(expr.Right, i)
	if rightErr != nil {
		return nil, rightErr
	}

	switch expr.Operator.LexemeType {
	case LexemePlus:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l, r Number) Value { return l + r },
				stringFunc: func(l, r String) Value { return l + r },
			},
		)
	case LexemeDash:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l, r Number) Value { return l - r },
			},
		)
	case LexemeForwardSlash:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l, r Number) Value { return l / r },
			},
		)
	case LexemeStar:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l, r Number) Value { return l * r },
			},
		)
	case LexemeEqualEqual:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l, r Number) Value { return Bool(l == r) },
				boolFunc:   func(l, r Bool) Value { return Bool(l == r) },
				stringFunc: func(l, r String) Value { return Bool(l == r) },
			},
		)
	case LexemeBangEqual:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l, r Number) Value { return Bool(l != r) },
				boolFunc:   func(l, r Bool) Value { return Bool(l != r) },
				stringFunc: func(l, r String) Value { return Bool(l != r) },
			},
		)
	case LexemeGreaterThanOrEqual:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l, r Number) Value { return Bool(l >= r) },
			},
		)
	case LexemeGreaterThan:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l, r Number) Value { return Bool(l > r) },
			},
		)
	case LexemeLessThanOrEqual:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l, r Number) Value { return Bool(l <= r) },
			},
		)
	case LexemeLessThan:
		return i.binaryOperation(
			left, right, expr.Operator,
			binaryOpConfig{
				numberFunc: func(l, r Number) Value { return Bool(l < r) },
			},
		)
	default:
		panic("unreachable")
	}
}

func (i interpreter) VisitGroupingExpr(expr Grouping) (Value, error) {
	return Accept(expr.Expression, i)
}

func (i interpreter) VisitLiteralExpr(expr Literal) (Value, error) {
	return expr.Value, nil
}

func (i interpreter) VisitUnaryExpr(expr Unary) (Value, error) {
	switch expr.Operator.LexemeType {
	case LexemeDash:
		right, rightErr := Accept(expr.Right, i)
		if rightErr != nil {
			return nil, rightErr
		}

		r, rok := right.(Number)

		if !rok {
			return nil, fmt.Errorf("unary operator %s needs a number, got %T", expr.Operator.Text, right)
		}

		return -1.0 * r, nil
	case LexemeBang:
		right, rightErr := Accept(expr.Right, i)
		if rightErr != nil {
			return nil, rightErr
		}

		r, rok := right.(Bool)

		if !rok {
			return nil, fmt.Errorf("unary operator %s needs a boolean, got %T", expr.Operator.Text, right)
		}

		return !r, nil
	default:
		panic("unreachable")
	}
}
