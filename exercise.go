// RightTriangle
// InvertedRightTriangle
// Triangle
// InvertedTriangle

package main

import "fmt"

func RightTriangle(n int) {
	for i := 1; i <= n; i++ {
		for j := 1; j <= i; j++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}

func InvertedRightTriangle(n int) {
	for i := n; i >= 1; i-- {
		for j := 1; j <= i; j++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}

func LeftTriangle(n int) {
	for i := 1; i <= n; i++ {
		for j := 1; j <= n-i; j++ {
			fmt.Print(" ")
		}
		for k := 1; k <= i; k++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}

func InvertedLeftTriangle(n int) {
	for i := n; i >= 1; i-- {
		for j := 1; j <= n-i; j++ {
			fmt.Print(" ")
		}
		for k := 1; k <= i; k++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}

func Triangle(n int) {
	for i := 1; i <= n; i++ {
		for j := 1; j <= n-i; j++ {
			fmt.Print(" ")
		}
		for k := 1; k <= (2 * i - 1); k++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}

func InvertedTriangle(n int) {
	for i := n; i >= 1; i-- {
		for j := 1; j <= n-i; j++ {
			fmt.Print(" ")
		}
		for k := 1; k <= (2 * i - 1); k++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}

func Diamond

func main() {
	n := 5
	
	fmt.Println("Right Triangle:")
	RightTriangle(n)

	fmt.Println("\nInverted Right Triangle:")
	InvertedRightTriangle(n)

	fmt.Println("\nLeft Triangle:")
	LeftTriangle(n)

	fmt.Println("\nInverted Left Triangle:")
	InvertedLeftTriangle(n)

	fmt.Println("\nTriangle:")
	Triangle(n)

	fmt.Println("\nInverted Triangle:")
	InvertedTriangle(n)
}