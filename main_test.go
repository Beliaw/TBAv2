package main

import (
	"reflect"
	"testing"
)

func TestSplitContohPDF(t *testing.T) {
	got := Split("total = (harga + 500) * jumlah;")
	want := []string{"total", "=", "(", "harga", "+", "500", ")", "*", "jumlah", ";"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestSplitTempel(t *testing.T) {
	cases := map[string][]string{
		"x=5;":    {"x", "=", "5", ";"},
		"2total":  {"2total"},
		"3.14":    {"3.14"},
		"a+b*c/d": {"a", "+", "b", "*", "c", "/", "d"},
	}
	for src, want := range cases {
		if got := Split(src); !reflect.DeepEqual(got, want) {
			t.Errorf("Split(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestClassifyAccept(t *testing.T) {
	cases := map[string]TokenType{
		"x": VAR, "_a1": VAR, "int": VAR, "Total_2": VAR,
		"0": INT_LIT, "500": INT_LIT,
		"=": ASSIGN,
		"+": ARITH_OP, "-": ARITH_OP, "*": ARITH_OP, "/": ARITH_OP,
		"(": LPAREN, ")": RPAREN, ";": SEMI,
	}
	for lex, want := range cases {
		got, ok := Classify(lex)
		if !ok || got != want {
			t.Errorf("Classify(%q) = %v,%v want %v", lex, got, ok, want)
		}
	}
}

func TestClassifyReject(t *testing.T) {
	for _, lex := range []string{"2total", "3.14", "!", "@", "", "{", "}", ",", "<", "x@", "a-b"} {
		if tk, ok := Classify(lex); ok {
			t.Errorf("Classify(%q) harusnya ditolak, dapat %v", lex, tk)
		}
	}
}

func TestTokenizeContohPDF(t *testing.T) {
	lex := []string{"total", "=", "(", "harga", "+", "500", ")", "*", "jumlah", ";"}
	want := []TokenType{VAR, ASSIGN, LPAREN, VAR, ARITH_OP, INT_LIT, RPAREN, ARITH_OP, VAR, SEMI}
	got, ok := Tokenize(lex)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v ok=%v", got, ok)
	}
}

func TestTokenizeGagal(t *testing.T) {
	if _, ok := Tokenize([]string{"2total", "=", "10", ";"}); ok {
		t.Error("2total harusnya ditolak")
	}
}