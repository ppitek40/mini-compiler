package main

import (
	"fmt"
	"os"
)

func main() {
	dat, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	tokens := lexer(dat)
	fmt.Printf("Tokens: %#v\n", tokens)
	parser := NewParser(tokens)
	ast := parser.Parse()

	fmt.Printf("AST: %#v\n", ast)
}
