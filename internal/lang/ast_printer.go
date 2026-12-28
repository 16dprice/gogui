package lang

import (
	"fmt"
)

type ASTPrinter struct{}

func (ap ASTPrinter) VisitBinaryExpr(expr Binary) string {
	left := Accept(expr.Left, ap)
	right := Accept(expr.Right, ap)

	return fmt.Sprintf(
		"(%s %s %s)",
		expr.Operator.Text,
		left,
		right,
	)
}

func (ap ASTPrinter) VisitGroupingExpr(expr Grouping) string {
	return fmt.Sprintf(
		"(group %s)",
		Accept(expr.Expression, ap),
	)
}

func (ap ASTPrinter) VisitLiteralExpr(expr Literal) string {
	return fmt.Sprintf(
		"(literal %v)",
		expr.Value,
	)
}

func (ap ASTPrinter) VisitUnaryExpr(expr Unary) string {
	return fmt.Sprintf(
		"(%s %s)",
		expr.Operator.Text,
		Accept(expr.Right, ap),
	)
}
