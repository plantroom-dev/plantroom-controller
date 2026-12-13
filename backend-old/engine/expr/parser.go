package expr

import (
	"fmt"
	"strconv"
	"strings"
)

var levels = [][]string{{"||"}, {"&&"}, {"==", "!="}, {"<=", ">=", "<", ">"}, {"+", "-"}, {"*", "/"}}

func letter(c byte) bool { return c == '_' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }
func digit(c byte) bool  { return c >= '0' && c <= '9' }

type ParserError struct {
	Offset  int
	Message string
}

func (e *ParserError) Error() string { return fmt.Sprintf("byte %d: %s", e.Offset, e.Message) }

func Parse(source string) (*Expression, *ParserError) {
	p := parser{s: source}
	n, err := p.expression()
	if err != nil {
		return nil, err
	}

	p.whitespace()
	if p.i != len(source) {
		return nil, p.fail("expected end of expression")
	}

	return &Expression{root: n, source: source}, nil
}

type parser struct {
	s string
	i int
}

func (p *parser) fail(msg string) *ParserError { return &ParserError{p.i, msg} }

func (p *parser) whitespace() {
	for p.i < len(p.s) && strings.ContainsRune(" \t\r\n", rune(p.s[p.i])) {
		p.i++
	}
}

func (p *parser) digits() {
	for p.i < len(p.s) && digit(p.s[p.i]) {
		p.i++
	}
}

func (p *parser) take(c byte) bool {
	if p.i < len(p.s) && p.s[p.i] == c {
		p.i++
		return true
	}
	return false
}

func (p *parser) expression() (*node, *ParserError) {
	n, err := p.binary(0)
	if err != nil {
		return nil, err
	}
	p.whitespace()
	if !p.take('?') {
		return n, nil
	}
	yes, err := p.expression()
	if err != nil {
		return nil, err
	}
	if !p.take(':') {
		return nil, p.fail("expected ':' after true branch")
	}
	no, err := p.expression()
	if err != nil {
		return nil, err
	}
	return &node{op: "?:", a: n, b: yes, c: no}, nil
}

func (p *parser) operator(ops []string) string {
	p.whitespace()
	for _, op := range ops {
		if strings.HasPrefix(p.s[p.i:], op) {
			p.i += len(op)
			return op
		}
	}
	return ""
}

func (p *parser) unary() (*node, *ParserError) {
	if op := p.operator([]string{"!", "-", "+"}); op != "" {
		arg, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &node{op: op, a: arg}, nil
	}
	return p.atom()
}

func (p *parser) binary(level int) (*node, *ParserError) {
	if level == len(levels) {
		return p.unary()
	}
	left, err := p.binary(level + 1)
	if err != nil {
		return nil, err
	}
	for {
		op := p.operator(levels[level])
		if op == "" {
			return left, nil
		}
		right, err := p.binary(level + 1)
		if err != nil {
			return nil, err
		}
		left = &node{op: op, a: left, b: right}
	}
}

func (p *parser) atom() (*node, *ParserError) {
	p.whitespace()
	start := p.i
	if start == len(p.s) {
		return nil, p.fail("expected expression")
	}
	c := p.s[start]
	switch {
	case p.take('('):
		n, err := p.expression()
		if err != nil {
			return nil, err
		}
		if !p.take(')') {
			return nil, p.fail("expected closing ')'")
		}
		return n, nil
	case letter(c):
		for {
			if p.i == len(p.s) || !letter(p.s[p.i]) {
				return nil, p.fail("expected name after '.'")
			}
			p.i++
			for p.i < len(p.s) && (letter(p.s[p.i]) || digit(p.s[p.i])) {
				p.i++
			}
			if !p.take('.') {
				break
			}
		}
		name := p.s[start:p.i]
		switch name {
		case "null":
			return &node{}, nil
		case "true", "false":
			return &node{value: name == "true"}, nil
		}
		return &node{name: name, offset: start}, nil
	case digit(c):
		p.digits()
		var v any
		var err error
		if p.take('.') {
			if p.i == len(p.s) || !digit(p.s[p.i]) {
				return nil, p.fail("expected fractional digits")
			}
			p.digits()
			v, err = strconv.ParseFloat(p.s[start:p.i], 64)
		} else {
			v, err = strconv.Atoi(p.s[start:p.i])
		}
		if err != nil {
			return nil, &ParserError{start, "number out of range"}
		}
		return &node{value: v}, nil
	case c == '"':
		p.i++
		var b strings.Builder
		for p.i < len(p.s) {
			if p.take('"') {
				return &node{value: b.String()}, nil
			}
			r, _, rest, err := strconv.UnquoteChar(p.s[p.i:], '"')
			if err != nil {
				return nil, p.fail("invalid string character or escape")
			}
			b.WriteRune(r)
			p.i = len(p.s) - len(rest)
		}
		return nil, p.fail("expected closing quote")
	default:
		return nil, p.fail("expected name or literal")
	}
}
