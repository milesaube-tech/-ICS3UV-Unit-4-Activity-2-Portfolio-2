/**
 * @author 
 * @version 1.0.0
 * @date 2025-12-08
 * @fileoverview Prints Fibonacci series up to a limit using a while loop.
 */

// variables
let limit: number = 0;
let first: number = 0;
let second: number = 1;
let next: number = 0;
let output: string = "0 ";

// input from the user
limit = Number(prompt("Enter the limit for Fibonacci series: ") || "0");


// while loop to generate the series
while (second <= limit) {
  output = output + second + " "
  next = first + second;
  first = second;
  second = next;
}

console.log(output)
console.log("Done.")