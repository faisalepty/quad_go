package piscine

import "github.com/01-edu/z01"

// HELPER FUNCTION: reusable/Keeps code DRY(do-not-repeat-yourself)
func drawRow(width int, left, middle, right rune) {
	for col := 0; col < width; col++ {
		switch col {
		case 0:
			z01.PrintRune(left)
		case width - 1:
			z01.PrintRune(right)
		default:
			z01.PrintRune(middle)
		}
	}
	z01.PrintRune('\n')
}

// QUAD A CODE: Rectangle Style A

func QuadA(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for height := 0; height < y; height++ {
		switch height {
		case 0:
			drawRow(x, 'o', '-', 'o')
		case y - 1:
			drawRow(x, 'o', '-', 'o')
		default:
			drawRow(x, '|', ' ', '|')
		}
	}
}

// QUAD B CODE: Rectangle Style B/ Corners and sides use different characters: (Top: /****\) (Middle: * *) (Bottom: \****/)

func QuadB(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for height := 0; height < y; height++ {
		switch height {
		case 0:
			drawRow(x, '/', '*', '\\')
		case y - 1:
			drawRow(x, '\\', '*', '/')
		default:
			drawRow(x, '*', ' ', '*')
		}
	}
}

// QUAD C CODE: Rectangle Style C: (Top corners: A) (Bottom corners: C) (Sides: B)

func QuadC(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for height := 0; height < y; height++ {
		switch height {
		case 0:
			drawRow(x, 'A', 'B', 'A')
		case y - 1:
			drawRow(x, 'C', 'B', 'C')
		default:
			drawRow(x, 'B', ' ', 'B')

		}
	}
}

// QUAD D CODE: Rectangle style D: (First and last rows are the same as A...C) (Middle rows: B...B)

func QuadD(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for height := 0; height < y; height++ {
		switch height {
		case 0, y - 1:
			drawRow(x, 'A', 'B', 'C')
		default:
			drawRow(x, 'B', ' ', 'B')
		}
	}
}

// QUAD E CODE: Mirrored corners

func QuadE(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for height := 0; height < y; height++ {
		switch height {
		case 0:
			drawRow(x, 'A', 'B', 'C')
		case y - 1:
			drawRow(x, 'C', 'B', 'A')
		default:
			drawRow(x, 'B', ' ', 'B')
		}
	}
}
