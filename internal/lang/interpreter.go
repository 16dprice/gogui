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

func (i interpreter) VisitBinaryExpr(expr Binary) Value {
	left := Accept(expr.Left, i)
	right := Accept(expr.Right, i)

	// TODO: these should support string operations as well
	switch expr.Operator.LexemeType {
	case LexemePlus:
		l, lok := left.(Number)
		r, rok := right.(Number)

		if !lok || !rok {
			panic(fmt.Sprintf("binary operator %s needs numbers, got %T and %T", expr.Operator.Text, left, right))
		}

		return l + r
	case LexemeDash:
		l, lok := left.(Number)
		r, rok := right.(Number)

		if !lok || !rok {
			panic(fmt.Sprintf("binary operator %s needs numbers, got %T and %T", expr.Operator.Text, left, right))
		}

		return l - r
	case LexemeForwardSlash:
		l, lok := left.(Number)
		r, rok := right.(Number)

		if !lok || !rok {
			panic(fmt.Sprintf("binary operator %s needs numbers, got %T and %T", expr.Operator.Text, left, right))
		}

		return l / r
	case LexemeStar:
		l, lok := left.(Number)
		r, rok := right.(Number)

		if !lok || !rok {
			panic(fmt.Sprintf("binary operator %s needs numbers, got %T and %T", expr.Operator.Text, left, right))
		}

		return l * r
	case LexemeEqualEqual:
		l, lok := left.(Number)
		r, rok := right.(Number)

		if !lok || !rok {
			panic(fmt.Sprintf("binary operator %s needs numbers, got %T and %T", expr.Operator.Text, left, right))
		}

		return Bool(l == r)
	case LexemeBangEqual:
		l, lok := left.(Number)
		r, rok := right.(Number)

		if !lok || !rok {
			panic(fmt.Sprintf("binary operator %s needs numbers, got %T and %T", expr.Operator.Text, left, right))
		}

		return Bool(l != r)
	case LexemeGreaterThanOrEqual:
		l, lok := left.(Number)
		r, rok := right.(Number)

		if !lok || !rok {
			panic(fmt.Sprintf("binary operator %s needs numbers, got %T and %T", expr.Operator.Text, left, right))
		}

		return Bool(l >= r)
	case LexemeGreaterThan:
		l, lok := left.(Number)
		r, rok := right.(Number)

		if !lok || !rok {
			panic(fmt.Sprintf("binary operator %s needs numbers, got %T and %T", expr.Operator.Text, left, right))
		}

		return Bool(l > r)
	case LexemeLessThanOrEqual:
		l, lok := left.(Number)
		r, rok := right.(Number)

		if !lok || !rok {
			panic(fmt.Sprintf("binary operator %s needs numbers, got %T and %T", expr.Operator.Text, left, right))
		}

		return Bool(l <= r)
	case LexemeLessThan:
		l, lok := left.(Number)
		r, rok := right.(Number)

		if !lok || !rok {
			panic(fmt.Sprintf("binary operator %s needs numbers, got %T and %T", expr.Operator.Text, left, right))
		}

		return Bool(l < r)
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
