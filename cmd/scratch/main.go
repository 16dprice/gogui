package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "a b    c"
	splits := strings.SplitAfter(text, " ")

	fmt.Printf("%q\n", splits)
}
