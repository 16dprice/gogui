package main

import (
	"fmt"
	"project2/internal/lang"
)

type ASTPrinter struct{}

func (ap ASTPrinter) VisitBinaryExpr(expr lang.Binary) string {
	left := lang.Accept(expr.Left, ap)
	right := lang.Accept(expr.Right, ap)

	return fmt.Sprintf(
		"(%s %s %s)",
		expr.Operator.Text,
		left,
		right,
	)
}

func (ap ASTPrinter) VisitGroupingExpr(expr lang.Grouping) string {
	return fmt.Sprintf(
		"(group %s)",
		lang.Accept(expr.Expression, ap),
	)
}

func (ap ASTPrinter) VisitLiteralExpr(expr lang.Literal) string {
	return fmt.Sprintf(
		"(literal %v)",
		expr.Value,
	)
}

func (ap ASTPrinter) VisitUnaryExpr(expr lang.Unary) string {
	return fmt.Sprintf(
		"(%s %s)",
		expr.Operator.Text,
		lang.Accept(expr.Right, ap),
	)
}

func main() {
	source := "5*2+1/4-2"

	lexer := lang.NewLexer(&source)
	nextLexeme := lexer.NextLexeme()
	lexemes := []lang.Lexeme{nextLexeme}

	for nextLexeme.LexemeType != lang.LexemeEOF {
		nextLexeme = lexer.NextLexeme()
		lexemes = append(lexemes, nextLexeme)
	}

	for _, l := range lexemes {
		fmt.Printf("%s: %s\n", l.LexemeType, source[l.StartPos:l.EndPos])
	}

	parser := lang.NewParser(lexemes)
	expression := parser.Parse()

	printer := ASTPrinter{}
	res := lang.Accept(expression, printer)
	fmt.Printf("%s\n", res)

	interpreter := lang.NewInterpreter()
	value := interpreter.Interpret(expression)
	fmt.Printf("%v\n", value)
}
