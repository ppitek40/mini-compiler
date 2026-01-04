package main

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
