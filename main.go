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

	var tokens []Token
	var buffer string
	for i := range dat {
		switch dat[i] {
		case '+':
			tokens = append(tokens, Token{token: string(dat[i]), tokenType: PLUS})
		case '-':
			tokens = append(tokens, Token{token: string(dat[i]), tokenType: MINUS})
		case '*':
			tokens = append(tokens, Token{token: string(dat[i]), tokenType: ASTERISK})
		case '/':
			tokens = append(tokens, Token{token: string(dat[i]), tokenType: SLASH})
		case '"':
			tokens = append(tokens, Token{token: string(dat[i]), tokenType: QUOTATION})
			break
		case '<':
			if dat[i+1] != '=' {
				tokens = append(tokens, Token{token: string(dat[i]), tokenType: LT})
			}
		case '>':
			if dat[i+1] != '=' {
				tokens = append(tokens, Token{token: string(dat[i]), tokenType: GT})
			}
		case '=':
			if dat[i+1] != '=' {
				tokens = append(tokens, Token{token: string(dat[i]), tokenType: ASSIGN})
			}
		case '!':
			if dat[i+1] != '=' {
				tokens = append(tokens, Token{token: string(dat[i]), tokenType: NEGATION})
			}
		}
		if dat[i] == '\n' {
			if buffer != "" {
				panic("Unrecognized command " + buffer)
			}
			continue
		}
		if dat[i] == ' ' {
			if buffer != "" {
				tokens = append(tokens, Token{token: buffer, tokenType: TEXT})
			}
		}
		buffer += string(dat[i])
		switch buffer {
		case "PRINT":
			buffer = ""
			tokens = append(tokens, Token{token: buffer, tokenType: PRINT})
			break
		case "IF":
			buffer = ""
			tokens = append(tokens, Token{token: buffer, tokenType: IF})
		case "ELSE":
			buffer = ""
			tokens = append(tokens, Token{token: buffer, tokenType: ELSE})
		case "VAR":
			buffer = ""
			tokens = append(tokens, Token{token: buffer, tokenType: VAR})
		case "FOR":
			buffer = ""
			tokens = append(tokens, Token{token: buffer, tokenType: FOR})
			break
		case "WHILE":
			buffer = ""
			tokens = append(tokens, Token{token: buffer, tokenType: WHILE})
			break
		case "!=":
			buffer = ""
			tokens = append(tokens, Token{token: buffer, tokenType: NOTEQ})
			break
		case "==":
			buffer = ""
			tokens = append(tokens, Token{token: buffer, tokenType: EQ})
			break
		case ">=":
			buffer = ""
			tokens = append(tokens, Token{token: buffer, tokenType: GTEQ})
		case "<=":
			buffer = ""
			tokens = append(tokens, Token{token: buffer, tokenType: LTEQ})

		}
	}
	for _, x := range tokens {
		fmt.Println(x.token)
	}
}

type Token struct {
	token     string
	tokenType TokenType
}

type TokenType int

const (
	Number TokenType = iota
	PRINT
	IF
	ELSE
	VAR
	WHILE
	ASSIGN
	PLUS
	MINUS
	ASTERISK
	SLASH
	EQ
	NOTEQ
	LT
	LTEQ
	GT
	GTEQ
	FOR
	QUOTATION
	NEGATION
	TEXT
)
