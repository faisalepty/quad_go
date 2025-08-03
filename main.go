package main

import (
	"Quad/piscine"

	"github.com/01-edu/z01"
)

func main() {
	printHeader("QuadA(5,3)")
	piscine.QuadA(5, 3)

	printHeader("QuadB(5,3)")
	piscine.QuadB(5, 3)

	printHeader("QuadC(5,3)")
	piscine.QuadC(5, 3)

	printHeader("QuadD(5,3)")
	piscine.QuadD(5, 3)

	printHeader("QuadE(5,3)")
	piscine.QuadE(5, 3)

	printHeader("QuadE(5,1)")
	piscine.QuadE(5, 1)
}

func printHeader(label string) {
	z01.PrintRune('\n')
	for _, r := range label {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
