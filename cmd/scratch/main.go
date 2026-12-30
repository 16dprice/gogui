package main

import (
	"fmt"
	"project2/internal/lang"
)

func main() {
	// source := "(5*2+1/(4-2)>=5+2-(1/5))==true"
	// source := "\"asv\" != \"aba\""
	source := ">=<="

	lexer := lang.NewLexer(&source)
	nextLexeme := lexer.NextLexeme()
	lexemes := []lang.Lexeme{nextLexeme}

	for nextLexeme.LexemeType != lang.LexemeEOF {
		nextLexeme = lexer.NextLexeme()
		lexemes = append(lexemes, nextLexeme)
	}

	for _, l := range lexemes {
		fmt.Printf("%s: %s\n", l.LexemeType.DebugString(), source[l.StartPos:l.EndPos])
	}

	parser := lang.NewParser(lexemes)
	expression, err := parser.Parse()
	if err != nil {
		fmt.Printf("%+v\n", err)
		return
	}

	printer := lang.ASTPrinter{}
	res, err := lang.Accept(expression, printer)
	if err != nil {
		fmt.Printf("%+v\n", err)
		return
	}

	fmt.Printf("%s\n", res)

	interpreter := lang.NewInterpreter()
	value, err := interpreter.Interpret(expression)
	if err != nil {
		fmt.Printf("%+v\n", err)
		return
	}

	fmt.Printf("%v\n", value)
}
