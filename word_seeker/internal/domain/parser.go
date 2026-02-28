package domain

import (
	"fmt"
	"strings"
)

type tokenType int

const (
	tokenTerm tokenType = iota
	tokenAnd
	tokenOr
	tokenNot
	tokenLBracket
	tokenRBracket
)

type Token struct {
	Typ tokenType
	Val string
}

func Tokenize(input string) []Token {
	input = strings.ReplaceAll(input, "(", " ( ")
	input = strings.ReplaceAll(input, ")", " ) ")

	parts := strings.Fields(input)

	tokens := make([]Token, 0, len(parts))

	for _, p := range parts {
		switch strings.ToUpper(p) {
			case "AND":
				tokens = append(tokens, Token{Typ: tokenAnd})
			case "OR":
				tokens = append(tokens, Token{Typ: tokenOr})
			case "NOT":
				tokens = append(tokens, Token{Typ: tokenNot})
			case "(":
				tokens = append(tokens, Token{Typ: tokenLBracket})
			case ")":
				tokens = append(tokens, Token{Typ: tokenRBracket})
			default:
				tokens = append(tokens, Token{
					Typ: tokenTerm,
					Val: strings.ToLower(p),
				})
		}
	}

	return tokens
}

type Parser struct {
	Tokens []Token
	Pos int
}

func (p *Parser) Peek() *Token {
	if p.Pos >= len(p.Tokens) {
		return nil
	}
	return &p.Tokens[p.Pos]
}

func (p *Parser) Consume() {
  	p.Pos++
}

func (p *Parser) ParseOr() (QueryNode, error) {
	left, err := p.ParseAnd()
	if err != nil {
		return nil, err
	}

	for ;; {
		tok := p.Peek()
		if tok == nil || tok.Typ != tokenOr {
			break
		}
		p.Consume()

		right, err := p.ParseAnd()
		if err != nil {
			return nil, err
		}

		left = &OrNode{Left: left, Right: right}
	}

	return left, nil
}

func (p *Parser) ParseAnd() (QueryNode, error) {
	left, err := p.ParseUnary()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.Peek()
		if tok == nil || tok.Typ != tokenAnd {
			break
		}
		p.Consume()

		right, err := p.ParseUnary()
		if err != nil {
			return nil, err
		}

		left = &AndNode{Left: left, Right: right}
	}

	return left, nil
}

func (p *Parser) ParseUnary() (QueryNode, error) {
	tok := p.Peek()
	if tok == nil {
		return nil, fmt.Errorf("Unexpected end of expression.")
	}

	if tok.Typ == tokenNot {
		p.Consume()
		stmt, err := p.ParseUnary()
		if err != nil {
			return nil, err
		}
		return &NotNode{Stmt: stmt}, nil
	}

	return p.ParsePrimary()
}

func (p *Parser) ParsePrimary() (QueryNode, error) {
	tok := p.Peek()
	if tok == nil {
		return nil, fmt.Errorf("Unexpected end of expression.")
	}

	if tok.Typ == tokenTerm {
		p.Consume()
		return &TermNode{Term: tok.Val}, nil
	}

	if tok.Typ == tokenLBracket {
		p.Consume()
		node, err := p.ParseOr()
		if err != nil {
		return nil, err
		}

		if p.Peek() == nil || p.Peek().Typ != tokenRBracket {
		return nil, fmt.Errorf("Expected )")
		}
		p.Consume()
		return node, nil
	}

	return nil, fmt.Errorf("Invalid token.")
}

func ParseQuery(input string) (QueryNode, error) {
	tokens := Tokenize(input)
	p := &Parser{Tokens: tokens}
	return p.ParseOr()
}
