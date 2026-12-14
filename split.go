package main

func Split(src string) []string {
	var out []string
	var buf []byte

	flush := func() {
		if len(buf) > 0 {
			out = append(out, string(buf))
			buf = buf[:0]
		}
	}

	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			flush()
		case c == '(' || c == ')' || c == ';' || c == '=' ||
			c == '+' || c == '-' || c == '*' || c == '/':
			flush()
			out = append(out, string(c))
		default:
			buf = append(buf, c)
		}
	}
	flush()
	return out
}