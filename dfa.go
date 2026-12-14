package main

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// dfaVariable
// q0 --(huruf atau _)--> q1 ; q1 --(huruf/digit/_)--> q1 ; accept = q1
func dfaVariable(s string) bool {
	const (
		q0 = iota
		q1
		dead
	)
	st := q0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch st {
		case q0:
			if isLetter(c) || c == '_' {
				st = q1
			} else {
				st = dead
			}
		case q1:
			if isLetter(c) || isDigit(c) || c == '_' {
				st = q1
			} else {
				st = dead
			}
		}
		if st == dead {
			return false
		}
	}
	return st == q1
}

// dfaInteger
// q0 --digit--> q1 ; q1 --digit--> q1 ; accept = q1
func dfaInteger(s string) bool {
	const (
		q0 = iota
		q1
		dead
	)
	st := q0
	for i := 0; i < len(s); i++ {
		if isDigit(s[i]) {
			st = q1
		} else {
			st = dead
		}
		if st == dead {
			return false
		}
	}
	return st == q1
}

// dfaAssignOp
// q0 --'='--> q1 ; accept = q1
func dfaAssignOp(s string) bool {
	const (
		q0 = iota
		q1
		dead
	)
	st := q0
	for i := 0; i < len(s); i++ {
		if st == q0 && s[i] == '=' {
			st = q1
		} else {
			st = dead
		}
		if st == dead {
			return false
		}
	}
	return st == q1
}

// dfaArithOp
// q0 --(+ - * /)--> q1 ; accept = q1
func dfaArithOp(s string) bool {
	const (
		q0 = iota
		q1
		dead
	)
	st := q0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if st == q0 && (c == '+' || c == '-' || c == '*' || c == '/') {
			st = q1
		} else {
			st = dead
		}
		if st == dead {
			return false
		}
	}
	return st == q1
}

// dfaDelimiter
// q0 --( ) ;--> q1 ; accept = q1
func dfaDelimiter(s string) bool {
	const (
		q0 = iota
		q1
		dead
	)
	st := q0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if st == q0 && (c == '(' || c == ')' || c == ';') {
			st = q1
		} else {
			st = dead
		}
		if st == dead {
			return false
		}
	}
	return st == q1
}

func delimiterType(c byte) TokenType {
	switch c {
	case '(':
		return LPAREN
	case ')':
		return RPAREN
	}
	return SEMI
}

func Classify(lex string) (TokenType, bool) {
	if dfaVariable(lex) {
		return VAR, true
	}
	if dfaInteger(lex) {
		return INT_LIT, true
	}
	if dfaAssignOp(lex) {
		return ASSIGN, true
	}
	if dfaArithOp(lex) {
		return ARITH_OP, true
	}
	if dfaDelimiter(lex) {
		return delimiterType(lex[0]), true
	}
	return "", false
}

func Tokenize(lexemes []string) ([]TokenType, bool) {
	toks := []TokenType{}
	for _, l := range lexemes {
		t, ok := Classify(l)
		if !ok {
			return nil, false
		}
		toks = append(toks, t)
	}
	return toks, true
}