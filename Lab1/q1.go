package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!")

	var a int = 20
	var b int = 7

	var x float64 = 12.5
	var y float64 = 4.2

	fmt.Println("\n--- Integer Operations ---")
	fmt.Printf("a = %d, b = %d\n", a, b)
	fmt.Printf("Addition:       %d + %d = %d\n", a, b, a+b)
	fmt.Printf("Subtraction:    %d - %d = %d\n", a, b, a-b)
	fmt.Printf("Multiplication: %d * %d = %d\n", a, b, a*b)

	fmt.Println("\n--- Floating-Point Operations ---")
	fmt.Printf("x = %.2f, y = %.2f\n", x, y)
	fmt.Printf("Addition:       %.2f + %.2f = %.2f\n", x, y, x+y)
	fmt.Printf("Subtraction:    %.2f - %.2f = %.2f\n", x, y, x-y)
	fmt.Printf("Multiplication: %.2f * %.2f = %.2f\n", x, y, x*y)
}
