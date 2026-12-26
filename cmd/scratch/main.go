package main

import (
	"fmt"
	"project2/internal/lang"
)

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
}
