package expression

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type tokenType int

const (
	tokNumber tokenType = iota
	tokOp
	tokLParen
	tokRParen
	tokComma
	tokIdent
	tokEOF
)

type token struct {
	typ tokenType
	val string
}

type lexer struct {
	input string
	pos   int
}

func (l *lexer) next() token {
	l.skipSpace()
	if l.pos >= len(l.input) {
		return token{typ: tokEOF}
	}

	ch := l.input[l.pos]

	if ch >= '0' && ch <= '9' || ch == '.' {
		start := l.pos
		for l.pos < len(l.input) && (l.input[l.pos] >= '0' && l.input[l.pos] <= '9' || l.input[l.pos] == '.') {
			l.pos++
		}
		return token{typ: tokNumber, val: l.input[start:l.pos]}
	}

	if ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch == '_' {
		start := l.pos
		for l.pos < len(l.input) && (l.input[l.pos] >= 'a' && l.input[l.pos] <= 'z' || l.input[l.pos] >= 'A' && l.input[l.pos] <= 'Z' || l.input[l.pos] == '_') {
			l.pos++
		}
		return token{typ: tokIdent, val: l.input[start:l.pos]}
	}

	l.pos++

	switch ch {
	case '+', '-', '*', '/', '%', '^':
		if ch == '*' && l.pos < len(l.input) && l.input[l.pos] == '*' {
			l.pos++
			return token{typ: tokOp, val: "**"}
		}
		return token{typ: tokOp, val: string(ch)}
	case '(':
		return token{typ: tokLParen, val: "("}
	case ')':
		return token{typ: tokRParen, val: ")"}
	case ',':
		return token{typ: tokComma, val: ","}
	}

	return token{typ: tokEOF}
}

func (l *lexer) skipSpace() {
	for l.pos < len(l.input) && l.input[l.pos] == ' ' {
		l.pos++
	}
}

type parser struct {
	lex *lexer
	cur token
}

func (p *parser) next() {
	p.cur = p.lex.next()
}

var allowedFuncs = map[string]func(float64) float64{
	"abs":   math.Abs,
	"sqrt":  math.Sqrt,
	"sin":   math.Sin,
	"cos":   math.Cos,
	"log":   math.Log,
	"ceil":  math.Ceil,
	"floor": math.Floor,
	"round": math.Round,
}

var multiArgFuncs = map[string]func([]float64) float64{
	"max": func(args []float64) float64 {
		if len(args) == 0 {
			return 0
		}
		m := args[0]
		for _, v := range args[1:] {
			if v > m {
				m = v
			}
		}
		return m
	},
	"min": func(args []float64) float64 {
		if len(args) == 0 {
			return 0
		}
		m := args[0]
		for _, v := range args[1:] {
			if v < m {
				m = v
			}
		}
		return m
	},
}

func Eval(expr string) (float64, error) {
	if strings.TrimSpace(expr) == "" {
		return 0, fmt.Errorf("empty expression")
	}

	p := &parser{lex: &lexer{input: expr}}
	p.next()
	result, err := p.parseExpr()
	if err != nil {
		return 0, err
	}
	if p.cur.typ != tokEOF {
		return 0, fmt.Errorf("unexpected token: %s", p.cur.val)
	}
	return result, nil
}

func (p *parser) parseExpr() (float64, error) {
	left, err := p.parseTerm()
	if err != nil {
		return 0, err
	}

	for p.cur.typ == tokOp && (p.cur.val == "+" || p.cur.val == "-") {
		op := p.cur.val
		p.next()
		right, err := p.parseTerm()
		if err != nil {
			return 0, err
		}
		if op == "+" {
			left += right
		} else {
			left -= right
		}
	}

	return left, nil
}

func (p *parser) parseTerm() (float64, error) {
	left, err := p.parsePrePowerUnary()
	if err != nil {
		return 0, err
	}

	for p.cur.typ == tokOp && (p.cur.val == "*" || p.cur.val == "/" || p.cur.val == "%") {
		op := p.cur.val
		p.next()
		right, err := p.parsePrePowerUnary()
		if err != nil {
			return 0, err
		}
		switch op {
		case "*":
			left *= right
		case "/":
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			left /= right
		case "%":
			left = math.Mod(left, right)
		}
	}

	return left, nil
}

func (p *parser) parsePrePowerUnary() (float64, error) {
	if p.cur.typ == tokOp && (p.cur.val == "-" || p.cur.val == "+") {
		op := p.cur.val
		p.next()
		val, err := p.parsePrePowerUnary()
		if err != nil {
			return 0, err
		}
		if op == "-" {
			return -val, nil
		}
		return val, nil
	}
	return p.parsePower()
}

func (p *parser) parsePower() (float64, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return 0, err
	}

	for p.cur.typ == tokOp && p.cur.val == "**" {
		p.next()
		right, err := p.parsePrePowerUnary()
		if err != nil {
			return 0, err
		}
		left = math.Pow(left, right)
	}

	return left, nil
}

func (p *parser) parsePrimary() (float64, error) {
	switch p.cur.typ {
	case tokNumber:
		val, err := strconv.ParseFloat(p.cur.val, 64)
		if err != nil {
			return 0, err
		}
		p.next()
		return val, nil
	case tokIdent:
		name := p.cur.val
		p.next()

		if p.cur.typ != tokLParen {
			return 0, fmt.Errorf("expected ( after function %s", name)
		}
		p.next()

		var args []float64
		for p.cur.typ != tokRParen {
			arg, err := p.parseExpr()
			if err != nil {
				return 0, err
			}
			args = append(args, arg)
			if p.cur.typ == tokComma {
				p.next()
			}
		}
		p.next()

		if fn, ok := allowedFuncs[name]; ok {
			if len(args) != 1 {
				return 0, fmt.Errorf("%s requires 1 argument", name)
			}
			return fn(args[0]), nil
		}
		if fn, ok := multiArgFuncs[name]; ok {
			return fn(args), nil
		}
		return 0, fmt.Errorf("unknown function: %s", name)
	case tokLParen:
		p.next()
		val, err := p.parseExpr()
		if err != nil {
			return 0, err
		}
		if p.cur.typ != tokRParen {
			return 0, fmt.Errorf("expected )")
		}
		p.next()
		return val, nil
	}

	return 0, fmt.Errorf("unexpected token: %s", p.cur.val)
}
