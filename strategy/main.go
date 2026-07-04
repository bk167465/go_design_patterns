package main

import (
	"fmt"
	"strings"
)

// Strategy separtes an algo into it's skeleton and concrete implementation steps
// which cam be varied at run time

type OutputFormat int

const (
	MarkDown OutputFormat = iota
	Html
)

type ListStrategy interface {
	Start(builder *strings.Builder)
	End(builder *strings.Builder)
	AddListItem(builder *strings.Builder, item string)
}

type MarkDownListStrtaegy struct{}

func (m *MarkDownListStrtaegy) Start(builder *strings.Builder) {}

func (m *MarkDownListStrtaegy) End(builder *strings.Builder) {}

func (m *MarkDownListStrtaegy) AddListItem(builder *strings.Builder, item string) {
	builder.WriteString("*" + item + "\n")
}

type HtmlListStrtaegy struct{}

func (m *HtmlListStrtaegy) Start(builder *strings.Builder) {
	builder.WriteString("<ul>\n")
}

func (m *HtmlListStrtaegy) End(builder *strings.Builder) {
	builder.WriteString("<ul>\n")
}

func (m *HtmlListStrtaegy) AddListItem(builder *strings.Builder, item string) {
	builder.WriteString(" <li>" + item + "</li>\n")
}

type TextProcessor struct {
	builder      strings.Builder
	listStrategy ListStrategy
}

func NewTextProcessor(listStrategy ListStrategy) *TextProcessor {
	return &TextProcessor{strings.Builder{}, listStrategy}
}

func (t *TextProcessor) SetOutputFormat(fmt OutputFormat) {
	switch fmt {
	case MarkDown:
		t.listStrategy = &MarkDownListStrtaegy{}
	case Html:
		t.listStrategy = &HtmlListStrtaegy{}
	}
}

func (t *TextProcessor) AppendList(items []string) {
	s := t.listStrategy
	s.Start(&t.builder)
	for _, item := range items {
		s.AddListItem(&t.builder, item)
	}
	s.End(&t.builder)
}

func (t *TextProcessor) Reset() {
	t.builder.Reset()
}

func (t *TextProcessor) String() string {
	return t.builder.String()
}

func main() {
	tp := NewTextProcessor(&MarkDownListStrtaegy{})
	tp.AppendList([]string{"foo", "bar", "baz"})
	fmt.Println(tp)

	tp.Reset()
	tp.SetOutputFormat(Html)
	tp.AppendList([]string{"foo", "bar", "baz"})
	fmt.Println(tp)

}
