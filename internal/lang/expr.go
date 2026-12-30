package lang

import "fmt"

type Expr interface{}

func Accept[T any](e Expr, v Visitor[T]) (T, error) {
	switch exprType := e.(type) {
	case Binary:
		return v.VisitBinaryExpr(exprType)
	case Grouping:
		return v.VisitGroupingExpr(exprType)
	case Literal:
		return v.VisitLiteralExpr(exprType)
	case Unary:
		return v.VisitUnaryExpr(exprType)
	default:
		panic(fmt.Sprintf("Missing case for expression `%+v`", e))
	}
}

// This is used as a way to compile-time check that a given type listed in this
// array is actually an Expr. That is, if you create a new struct that you
// want to make sure is type-compatible as an Expr, you can add it to this
// and the compiler will enforce that the struct actually is an Expr.
//
//lint:ignore U1000 compile-time-check-helper
var exprCheck []Expr = []Expr{
	&Binary{},
	&Grouping{},
	&Literal{},
	&Unary{},
}

type Binary struct {
	Left     Expr
	Operator Lexeme
	Right    Expr
}

type Grouping struct {
	Expression Expr
}

type Value interface{ isValue() }

type Number float32
type Bool bool
type String string
type Nil struct{}

func (Number) isValue() {}
func (Bool) isValue()   {}
func (String) isValue() {}

func (Nil) isValue()       {}
func (Nil) String() string { return "nil" }

//lint:ignore U1000 compile-time-check-helper
var valCheck []Value = []Value{
	Number(0),
	Bool(true),
	String(""),
	Nil{},
}

type Literal struct {
	Value Value
}

type Unary struct {
	Operator Lexeme
	Right    Expr
}

type Visitor[T any] interface {
	VisitBinaryExpr(expr Binary) (T, error)
	VisitGroupingExpr(expr Grouping) (T, error)
	VisitLiteralExpr(expr Literal) (T, error)
	VisitUnaryExpr(expr Unary) (T, error)
}
