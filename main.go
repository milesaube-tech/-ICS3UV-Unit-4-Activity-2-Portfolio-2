/**
 * @author
 * @version 1.0.0
 * @date 2025-12-08
 * @fileoverview Prints Fibonacci series up to a limit using a while-like loop.
 */

package main

import ("fmt")

func main() {
	// variables
	var limit int
	first := 0
	second := 1
	next := 0
	output := "0 "

	// input from the user
	fmt.Print("Enter the limit for Fibonacci series: ")
	fmt.Scan(&limit)

	// for loop
	for second <= limit {
		output = output + fmt.Sprintf("%d ", second)
		next = first + second
		first = second
		second = next
	}

	fmt.Println(output)
	fmt.Println("Done.")
}
