package lang

import (
	"fmt"
)

type ASTPrinter struct{}

func (ap ASTPrinter) VisitBinaryExpr(expr Binary) (string, error) {
	left, leftErr := Accept(expr.Left, ap)
	if leftErr != nil {
		return "", leftErr
	}
	right, rightErr := Accept(expr.Right, ap)
	if rightErr != nil {
		return "", rightErr
	}

	return fmt.Sprintf(
		"(%s %s %s)",
		expr.Operator.Text,
		left,
		right,
	), nil
}

func (ap ASTPrinter) VisitGroupingExpr(expr Grouping) (string, error) {
	e, err := Accept(expr.Expression, ap)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"(group %s)",
		e,
	), nil
}

func (ap ASTPrinter) VisitLiteralExpr(expr Literal) (string, error) {
	return fmt.Sprintf(
		"(literal %v)",
		expr.Value,
	), nil
}

func (ap ASTPrinter) VisitUnaryExpr(expr Unary) (string, error) {
	right, err := Accept(expr.Right, ap)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"(%s %s)",
		expr.Operator.Text,
		right,
	), nil
}
