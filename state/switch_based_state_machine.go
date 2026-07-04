package main

type State3 int

const (
	Locked State3 = iota
	Failed
	Unlocked
)
