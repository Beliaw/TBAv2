package main

type TokenType string

const (
	VAR      TokenType = "VAR"
	INT_LIT  TokenType = "INT_LIT"
	ASSIGN   TokenType = "ASSIGN"
	ARITH_OP TokenType = "ARITH_OP"
	LPAREN   TokenType = "LPAREN"
	RPAREN   TokenType = "RPAREN"
	SEMI     TokenType = "SEMI"
)
