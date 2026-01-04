package main

func lexer(dat []byte) []Token {
	var tokens []Token
	var buffer string
	for i, char := range string(dat) {
		switch char {
		case '+':
			tokens = append(tokens, Token{token: string(char), tokenType: PLUS})
		case '-':
			tokens = append(tokens, Token{token: string(char), tokenType: MINUS})
		case '*':
			tokens = append(tokens, Token{token: string(char), tokenType: ASTERISK})
		case '/':
			tokens = append(tokens, Token{token: string(char), tokenType: SLASH})
		case '"':
			tokens = append(tokens, Token{token: string(char), tokenType: QUOTATION})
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
		if char == '\n' {
			if buffer != "" {
				panic("Unrecognized command " + buffer)
			}
			continue
		}
		if char == ' ' {
			if buffer != "" {
				tokens = append(tokens, Token{token: buffer, tokenType: TEXT})
				buffer = ""
			}
			continue
		}
		buffer += string(char)
		switch buffer {
		case "PRINT":
			tokens = append(tokens, Token{token: buffer, tokenType: PRINT})
			buffer = ""
		case "IF":
			tokens = append(tokens, Token{token: buffer, tokenType: IF})
			buffer = ""
		case "ELSE":
			tokens = append(tokens, Token{token: buffer, tokenType: ELSE})
			buffer = ""
		case "VAR":
			tokens = append(tokens, Token{token: buffer, tokenType: VAR})
			buffer = ""
		case "FOR":
			tokens = append(tokens, Token{token: buffer, tokenType: FOR})
			buffer = ""
		case "WHILE":
			tokens = append(tokens, Token{token: buffer, tokenType: WHILE})
			buffer = ""
		case "!=":
			tokens = append(tokens, Token{token: buffer, tokenType: NOTEQ})
			buffer = ""
		case "==":
			tokens = append(tokens, Token{token: buffer, tokenType: EQ})
			buffer = ""
		case ">=":
			tokens = append(tokens, Token{token: buffer, tokenType: GTEQ})
			buffer = ""
		case "<=":
			tokens = append(tokens, Token{token: buffer, tokenType: LTEQ})
			buffer = ""
		}
	}
	return tokens
}
