package main

import (
	"fmt"
	"project2/internal/lang"
)

func main() {
	// source := "(5*2+1/(4-2)>=5+2-(1/5))==true"
	source := "\"asv\" != \"aba\""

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
	} else {
		printer := lang.ASTPrinter{}
		res := lang.Accept(expression, printer)
		fmt.Printf("%s\n", res)

		interpreter := lang.NewInterpreter()
		value := interpreter.Interpret(expression)
		fmt.Printf("%v\n", value)
	}
}
