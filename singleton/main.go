package main

import "fmt"

// Some components only have one instances

func main() {
	db := GetSingletonDatabase()
	pop := db.GetPouplation("Seoul")
	fmt.Println(pop)

}
