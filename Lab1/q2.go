package main

import "fmt"

func main() {
	var a, b int
	var x, y float64

	for {
		fmt.Print("Enter two integers: ")
		_, err := fmt.Scan(&a, &b)
		if err != nil {
			fmt.Println("Invalid input! Please enter numbers only.")
			var discard string
			fmt.Scanln(&discard)
			continue
		}
		if a < -1000 || a > 1000 || b < -1000 || b > 1000 {
			fmt.Println("Out of range! Try again.")
			continue
		}
		break
	}

	for {
		fmt.Print("Enter two decimal number: ")
		_, err := fmt.Scan(&x, &y)
		if err != nil {
			fmt.Println("Invalid input! Please enter numbers only.")
			var discard string
			fmt.Scanln(&discard)
			continue
		}
		if x < -1000 || x > 1000 || y < -1000 || y > 1000 {
			fmt.Println("Out of range! Try again.")
			continue
		}
		break
	}

	fmt.Println("\nInteger results:")
	fmt.Println(a, "+", b, "=", a+b)
	fmt.Println(a, "-", b, "=", a-b)
	fmt.Println(a, "*", b, "=", a*b)

	fmt.Println("\nFloat results:")
	fmt.Printf("%.2f + %.2f = %.2f\n", x, y, x+y)
	fmt.Printf("%.2f - %.2f = %.2f\n", x, y, x-y)
	fmt.Printf("%.2f * %.2f = %.2f\n", x, y, x*y)
}
