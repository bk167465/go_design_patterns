package main

import (
	"fmt"
	"strings"
)

// dispatch - which function to call
// single dispatch - depends on name of request and type of receiver.
// double dispatch - depends on name of request and type of two receivers (type of visitor, type of element being visited)

type ExpressionVisitor interface {
	VisitDoubleExpression(e *DoubleExpression3)
	VisitAdditionExpression(e *AdditionExpression3)
}

type Expression3 interface {
	Accept(ev ExpressionVisitor)
}

type DoubleExpression3 struct {
	value float64
}

type AdditionExpression3 struct {
	left, right Expression3
}

func (d *DoubleExpression3) Accept(ev ExpressionVisitor) {
	ev.VisitDoubleExpression(d)
}

func (d *AdditionExpression3) Accept(ev ExpressionVisitor) {
	ev.VisitAdditionExpression(d)
}

type ExpressionPrinter struct {
	sb strings.Builder
}

func (ep *ExpressionPrinter) VisitDoubleExpression(e *DoubleExpression3) {
	ep.sb.WriteString(fmt.Sprintf("%g", e.value))
}

func (ep *ExpressionPrinter) VisitAdditionExpression(e *AdditionExpression3) {
	ep.sb.WriteRune('(')
	e.left.Accept(ep)

	ep.sb.WriteRune('+')
	e.right.Accept(ep)

	ep.sb.WriteRune(')')
}

func NewExpressionPrinter() *ExpressionPrinter {
	return &ExpressionPrinter{strings.Builder{}}
}

func (ep *ExpressionPrinter) String() string {
	return ep.sb.String()
}

type ExpressionEvaluator struct {
	result float64
}

func (ee *ExpressionEvaluator) VisitDoubleExpression(e *DoubleExpression3) {
	ee.result = e.value
}

func (ee *ExpressionEvaluator) VisitAdditionExpression(e *AdditionExpression3) {
	e.left.Accept(ee)
	x := ee.result
	e.right.Accept(ee)
	x += ee.result
	ee.result = x
}
