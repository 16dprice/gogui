package lang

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

	switch expr.Operator.LexemeType {
	case LexemePlus:
		return left + right
	case LexemeDash:
		return left - right
	case LexemeForwardSlash:
		return left / right
	case LexemeStar:
		return left * right
	}

	panic("not reachable")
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
		return -1.0 * Accept(expr.Right, i)
	}

	panic("not reachable")
}
