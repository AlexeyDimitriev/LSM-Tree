package domain

import (
	
)

type TermResolver interface {
	Resolve(term string) *Bitmap
	GetMaxDocId() int
	ResolveDateValidInDiapasone(from string, to string) *Bitmap
	ResolveDateCreatedInDiapasone(from string, to string) *Bitmap
}

type QueryNode interface {
	Evaluate(resolver TermResolver) *Bitmap
}

type TermNode struct {
	Term string
}

func (node *TermNode) Evaluate(resolver TermResolver) *Bitmap {
	res := resolver.Resolve(node.Term)
	if res == nil {
		return NewBitmap()
	}
	return res
}

type AndNode struct {
	Left QueryNode
	Right QueryNode
}

func (node *AndNode) Evaluate(resolver TermResolver) *Bitmap {
	left_res := node.Left.Evaluate(resolver)
	right_res := node.Right.Evaluate(resolver)
	return left_res.And(right_res)
}

type OrNode struct {
	Left QueryNode
	Right QueryNode
}

func (node *OrNode) Evaluate(resolver TermResolver) *Bitmap {
	left_res := node.Left.Evaluate(resolver)
	right_res := node.Right.Evaluate(resolver)
	return left_res.Or(right_res)
}

type NotNode struct {
	Stmt QueryNode
}

func (node *NotNode) Evaluate(resolver TermResolver) *Bitmap {
	stmt_res := node.Stmt.Evaluate(resolver)
	return stmt_res.Not(resolver.GetMaxDocId())
}

type DateRangeNode struct {
	DateType string // created, deleted
	From string
	To string
	ResolveType int // 0 - valid in diapasone, 1 - created in diapasone
}

func (node *DateRangeNode) Evaluate(resolver TermResolver) *Bitmap {
	if node.ResolveType == 0 {
		return resolver.ResolveDateValidInDiapasone(node.From, node.To)
	} else if node.ResolveType == 1 {
		return resolver.ResolveDateCreatedInDiapasone(node.From, node.To)
	} else {
		return nil
	}
}
