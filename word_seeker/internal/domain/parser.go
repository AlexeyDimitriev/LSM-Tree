package domain

import (
	"fmt"
	"strings"
	"regexp"
)

type tokenType int

const (
	tokenTerm tokenType = iota
	tokenAnd
	tokenOr
	tokenNot
	tokenLBracket
	tokenRBracket
	tokenCreated
	tokenValid
	tokenTo
	tokenLSqBracket
	tokenRSqBracket
)

type Token struct {
	Typ tokenType
	Val string
}

func Tokenize(input string) []Token {
	input = strings.ReplaceAll(input, "(", " ( ")
	input = strings.ReplaceAll(input, ")", " ) ")
	input = regexp.MustCompile(`(@created:)`).ReplaceAllString(input, " $1 ")
	input = regexp.MustCompile(`(@valid:)`).ReplaceAllString(input, " $1 ")
	input = strings.ReplaceAll(input, "[", " [ ")
	input = strings.ReplaceAll(input, "]", " ] ")
	input = regexp.MustCompile(`\bTO\b`).ReplaceAllString(input, " TO ")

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
				switch {
					case strings.HasPrefix(p, "@created:"):
						tokens = append(tokens, Token{Typ: tokenCreated, Val: strings.TrimPrefix(p, "@created:")})
					case strings.HasPrefix(p, "@valid:"):
						tokens = append(tokens, Token{Typ: tokenValid, Val: strings.TrimPrefix(p, "@valid:")})
					case p == "[":
						tokens = append(tokens, Token{Typ: tokenLSqBracket})
					case p == "]":
						tokens = append(tokens, Token{Typ: tokenRSqBracket})
					case strings.ToUpper(p) == "TO":
						tokens = append(tokens, Token{Typ: tokenTo})
					default:
						tokens = append(tokens, Token{
							Typ: tokenTerm,
							Val: strings.ToLower(p),
						})
				}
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

	if tok.Typ == tokenCreated || tok.Typ == tokenValid {
		p.Consume()
		
		if p.Peek() == nil || p.Peek().Typ != tokenLSqBracket {
			return nil, fmt.Errorf("Expected [")
		}
		p.Consume()

		from_token := p.Peek()
		if from_token == nil || from_token.Typ != tokenTerm {
			return nil, fmt.Errorf("Expected from date")
		}
		from_date := from_token.Val
		p.Consume()

		if p.Peek() == nil || p.Peek().Typ != tokenTo {
			return nil, fmt.Errorf("Expected TO")
		}
		p.Consume()

		to_token := p.Peek()
		if to_token == nil || to_token.Typ != tokenTerm {
			return nil, fmt.Errorf("Expected to date")
		}
		to_date := to_token.Val
		p.Consume()

		if p.Peek() == nil || p.Peek().Typ != tokenRSqBracket {
			return nil, fmt.Errorf("Expected ]")
		}
		p.Consume()

		resolve_type := 0
		if tok.Typ == tokenCreated {
			resolve_type = 1
		}

		return &DateRangeNode {
			DateType: "created",
			From: from_date,
			To: to_date,
			ResolveType: resolve_type,
		}, nil
	}

	return nil, fmt.Errorf("Invalid token.")
}

func ParseQuery(input string) (QueryNode, error) {
	tokens := Tokenize(input)
	p := &Parser{Tokens: tokens}
	return p.ParseOr()
}
