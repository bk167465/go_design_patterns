package main

import "strings"

// A type should have only one primay responsibility
// as a result it should have one reason to change.

// Journal here has only one role add and remove entries.
type Journal struct {
	entries    []string
	entryCount int
}

func (j *Journal) AddEntry(text string) int {
	j.entryCount++
	j.entries = append(j.entries, text)
	return j.entryCount
}

func (j *Journal) RemoveEntry(index int) {

}

func (j *Journal) String() string {
	return strings.Join(j.entries, "\n")
}

// separation of concerns
// Anything which is unrelated to that will break the SRP
func (j *Journal) Save(fileName string) {

}
