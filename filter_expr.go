package main

import (
	"fmt"
	"strings"
	"unicode"
)

// Keep quotes until operators have been identified. splitFilterTerms also
// parses LSF output, where parentheses and logical operators are ordinary data.
func filterTokens(query string) ([]string, error) {
	var tokens []string
	var quote rune
	escaped := false
	start := 0
	flush := func(end int) {
		if start < end {
			tokens = append(tokens, query[start:end])
		}
	}
	for i, r := range query {
		if quote != 0 {
			if escaped {
				escaped = false
			} else if r == '\\' {
				escaped = true
			} else if r == quote {
				quote = 0
			}
			continue
		}
		switch {
		case r == '\'' || r == '"':
			quote = r
		case unicode.IsSpace(r):
			flush(i)
			start = i + len(string(r))
		case r == '(' || r == ')' || r == '!' && !strings.HasPrefix(query[i:], "!="):
			flush(i)
			tokens = append(tokens, string(r))
			start = i + 1
		case r == '&' || r == '|':
			if i < start {
				continue
			}
			flush(i)
			if i+1 >= len(query) || query[i+1] != byte(r) {
				return nil, fmt.Errorf("请使用 && 或 ||")
			}
			tokens = append(tokens, query[i:i+2])
			start = i + 2
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("过滤条件引号不匹配")
	}
	flush(len(query))
	return tokens, nil
}

type filterParser[T any] struct {
	tokens  []string
	compile func(string) (func(T) bool, error)
}

func compileExpression[T any](query string, compile func(string) (func(T) bool, error)) (func(T) bool, error) {
	tokens, err := filterTokens(strings.ToLower(query))
	if err != nil || len(tokens) == 0 {
		return nil, err
	}
	p := filterParser[T]{tokens, compile}
	result, err := p.or()
	if err == nil && len(p.tokens) > 0 {
		return nil, fmt.Errorf("多余的右括号")
	}
	return result, err
}

func (p *filterParser[T]) peek() string {
	if len(p.tokens) == 0 {
		return ""
	}
	return p.tokens[0]
}
func (p *filterParser[T]) take(token string) bool {
	if p.peek() != token {
		return false
	}
	p.tokens = p.tokens[1:]
	return true
}

func (p *filterParser[T]) or() (func(T) bool, error) {
	left, err := p.and()
	for err == nil && (p.take("or") || p.take("||")) {
		right, e := p.and()
		if e != nil {
			return nil, e
		}
		prev := left
		left = func(v T) bool { return prev(v) || right(v) }
	}
	return left, err
}

func (p *filterParser[T]) and() (func(T) bool, error) {
	left, err := p.unary()
	for err == nil {
		switch p.peek() {
		case "", ")", "or", "||":
			return left, nil
		case "and", "&&":
			p.tokens = p.tokens[1:]
			// Adjacent conditions imply AND.
		}
		right, e := p.unary()
		if e != nil {
			return nil, e
		}
		prev := left
		left = func(v T) bool { return prev(v) && right(v) }
	}
	return nil, err
}

func (p *filterParser[T]) unary() (func(T) bool, error) {
	if p.take("not") || p.take("!") {
		inner, err := p.unary()
		if err != nil {
			return nil, err
		}
		return func(v T) bool { return !inner(v) }, nil
	}
	if p.take("(") {
		inner, err := p.or()
		if err != nil {
			return nil, err
		}
		if !p.take(")") {
			return nil, fmt.Errorf("缺少右括号")
		}
		return inner, nil
	}
	token := p.peek()
	switch token {
	case "", ")", "and", "&&", "or", "||":
		return nil, fmt.Errorf("缺少过滤条件")
	}
	p.tokens = p.tokens[1:]
	terms, err := splitFilterTerms(token)
	if err != nil || len(terms) != 1 {
		return nil, fmt.Errorf("无效过滤条件 %q", token)
	}
	return p.compile(terms[0])
}
