package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Syntax Error")
		return
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Syntax Error")
		return
	}

	tokens, ok := Tokenize(Split(string(data)))
	if !ok {
		fmt.Println("Syntax Error")
		return
	}

	names := make([]string, len(tokens))
	for i, t := range tokens {
		names[i] = string(t)
	}
	fmt.Println("[" + strings.Join(names, ", ") + "]")
}