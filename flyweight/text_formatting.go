package main

import (
	"strings"
	"unicode"
)

type FormattedText struct {
	plainText  string
	capitalise []bool
}

func NewFormattedText(plainText string) *FormattedText {
	return &FormattedText{plainText, make([]bool, len(plainText))}
}

func (f *FormattedText) String() string {
	sb := strings.Builder{}
	for i, v := range f.plainText {
		if f.capitalise[i] {
			sb.WriteRune(unicode.ToUpper(v))
		} else {
			sb.WriteRune(v)
		}
	}
	return sb.String()
}

func (f *FormattedText) Capitalise(start, end int) {
	for i := start; i <= end; i++ {
		f.capitalise[i] = true
	}
}

// flyweight pattern

type TextRange struct {
	Start, End               int
	Capitalise, Bold, Italic bool
}

func (t *TextRange) Covers(position int) bool {
	if t.Start <= position && position <= t.End {
		return true
	}
	return false
}

type BetterFormattedText struct {
	plainText  string
	formatting []*TextRange
}

func NewBetterFormattedText(plainText string) *BetterFormattedText {
	return &BetterFormattedText{plainText: plainText}
}

func (b *BetterFormattedText) Range(start, end int) *TextRange {
	r := &TextRange{start, end, false, false, false}
	b.formatting = append(b.formatting, r)
	return r
}

func (b *BetterFormattedText) String() string {
	sb := strings.Builder{}

	for i := range b.plainText {
		c := b.plainText[i]

		for _, r := range b.formatting {
			if r.Covers(i) && r.Capitalise {
				c = uint8(unicode.ToUpper(rune(c)))
			}
		}

		sb.WriteRune(rune(c))
	}

	return sb.String()
}
