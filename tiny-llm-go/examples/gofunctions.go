// Package gofunctions provides verified, standalone Go example functions across
// three categories (input, math, and output) used as the single source of truth
// to build the fine-tuning dataset for arnir0/Tiny-LLM.
//
// Each function is self-contained so it can be emitted directly into a
// generated `package main` program or generated standalone on request.
package gofunctions

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
)

// =============================================================================
// INPUT FUNCTIONS
// =============================================================================

// category: input
// desc: read an integer from standard input with a prompt
// imports: fmt
func readInt(prompt string) int {
	var v int
	fmt.Print(prompt)
	fmt.Scan(&v)
	return v
}

// category: input
// desc: read a floating-point number from standard input with a prompt
// imports: fmt
func readFloat(prompt string) float64 {
	var v float64
	fmt.Print(prompt)
	fmt.Scan(&v)
	return v
}

// category: input
// desc: read a single word string from standard input with a prompt
// imports: fmt
func readString(prompt string) string {
	var v string
	fmt.Print(prompt)
	fmt.Scan(&v)
	return v
}

// category: input
// desc: read a full line of text from standard input with a prompt
// imports: bufio,fmt,os,strings
func readLine(prompt string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(prompt)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

// category: input
// desc: read two integer variables from standard input
// imports: fmt
func readTwoInts(p1, p2 string) (int, int) {
	var a, b int
	fmt.Print(p1)
	fmt.Scan(&a)
	fmt.Print(p2)
	fmt.Scan(&b)
	return a, b
}

// category: input
// desc: read two float64 variables from standard input
// imports: fmt
func readTwoFloats(p1, p2 string) (float64, float64) {
	var a, b float64
	fmt.Print(p1)
	fmt.Scan(&a)
	fmt.Print(p2)
	fmt.Scan(&b)
	return a, b
}

// category: input
// desc: read three integer variables from standard input
// imports: fmt
func readThreeInts(p1, p2, p3 string) (int, int, int) {
	var a, b, c int
	fmt.Print(p1)
	fmt.Scan(&a)
	fmt.Print(p2)
	fmt.Scan(&b)
	fmt.Print(p3)
	fmt.Scan(&c)
	return a, b, c
}

// category: input
// desc: read a list of n integers from standard input
// imports: fmt
func readIntSlice(n int) []int {
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Printf("Enter value %d: ", i+1)
		fmt.Scan(&nums[i])
	}
	return nums
}

// =============================================================================
// MATH FUNCTIONS
// =============================================================================

// category: math
// desc: add two integers and return their sum
// imports:
func add(a, b int) int {
	return a + b
}

// category: math
// desc: subtract the second integer from the first
// imports:
func subtract(a, b int) int {
	return a - b
}

// category: math
// desc: multiply two integers and return their product
// imports:
func multiply(a, b int) int {
	return a * b
}

// category: math
// desc: divide two integers safely returning zero on division by zero
// imports:
func divide(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}

// category: math
// desc: compute the remainder of integer division safely
// imports:
func modulo(a, b int) int {
	if b == 0 {
		return 0
	}
	return a % b
}

// category: math
// desc: add two float64 numbers
// imports:
func addFloat(a, b float64) float64 {
	return a + b
}

// category: math
// desc: subtract two float64 numbers
// imports:
func subtractFloat(a, b float64) float64 {
	return a - b
}

// category: math
// desc: multiply two float64 numbers
// imports:
func multiplyFloat(a, b float64) float64 {
	return a * b
}

// category: math
// desc: divide two float64 numbers safely returning zero on division by zero
// imports:
func divideFloat(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

// category: math
// desc: return the square of an integer
// imports:
func square(n int) int {
	return n * n
}

// category: math
// desc: return the cube of an integer
// imports:
func cube(n int) int {
	return n * n * n
}

// category: math
// desc: raise an integer base to a non-negative integer exponent
// imports:
func power(base, exp int) int {
	res := 1
	for i := 0; i < exp; i++ {
		res *= base
	}
	return res
}

// category: math
// desc: return the absolute value of an integer
// imports:
func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// category: math
// desc: return the maximum of two integers
// imports:
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// category: math
// desc: return the minimum of two integers
// imports:
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// category: math
// desc: compute the average of two float64 numbers
// imports:
func averageTwo(a, b float64) float64 {
	return (a + b) / 2
}

// category: math
// desc: compute the average of three integers as a float64
// imports:
func averageThree(a, b, c int) float64 {
	return float64(a+b+c) / 3
}

// category: math
// desc: compute the area of a rectangle from width and height
// imports:
func rectArea(width, height int) int {
	return width * height
}

// category: math
// desc: compute the perimeter of a rectangle from width and height
// imports:
func rectPerimeter(width, height int) int {
	return 2 * (width + height)
}

// category: math
// desc: compute the area of a triangle from base and height
// imports:
func triangleArea(base, height float64) float64 {
	return 0.5 * base * height
}

// category: math
// desc: compute the area of a circle from its radius
// imports: math
func circleArea(radius float64) float64 {
	return math.Pi * radius * radius
}

// category: math
// desc: compute percent of an amount
// imports:
func percentOf(percent, amount float64) float64 {
	return percent * amount / 100
}

// category: math
// desc: compute the factorial of a non-negative integer
// imports:
func factorial(n int) int {
	res := 1
	for i := 2; i <= n; i++ {
		res *= i
	}
	return res
}

// category: math
// desc: sum all integers from start through end inclusive
// imports:
func sumRange(start, end int) int {
	total := 0
	for i := start; i <= end; i++ {
		total += i
	}
	return total
}

// category: math
// desc: compute the sum of squares of two integers
// imports:
func sumOfSquares(a, b int) int {
	return a*a + b*b
}

// category: math
// desc: evaluate the linear formula m*x + b
// imports:
func linear(m, x, b int) int {
	return m*x + b
}

// category: math
// desc: convert Celsius temperature to Fahrenheit
// imports:
func celsiusToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

// category: math
// desc: compute the hypotenuse of a right triangle
// imports: math
func hypotenuse(a, b float64) float64 {
	return math.Sqrt(a*a + b*b)
}

// category: math
// desc: compute the sum of a slice of integers
// imports:
func sumSlice(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// =============================================================================
// OUTPUT FUNCTIONS
// =============================================================================

// category: output
// desc: print a labeled integer result
// imports: fmt
func printInt(label string, value int) {
	fmt.Printf("%s: %d\n", label, value)
}

// category: output
// desc: print a labeled float64 result formatted to two decimal places
// imports: fmt
func printFloat(label string, value float64) {
	fmt.Printf("%s: %.2f\n", label, value)
}

// category: output
// desc: print a labeled string value
// imports: fmt
func printString(label string, value string) {
	fmt.Printf("%s: %s\n", label, value)
}

// category: output
// desc: print an integer binary math equation and its result
// imports: fmt
func printBinaryOp(op string, a, b, result int) {
	fmt.Printf("%d %s %d = %d\n", a, op, b, result)
}

// category: output
// desc: print a float64 binary math equation and its result
// imports: fmt
func printFloatOp(op string, a, b, result float64) {
	fmt.Printf("%.2f %s %.2f = %.2f\n", a, op, b, result)
}

// category: output
// desc: print a unary integer math expression and its result
// imports: fmt
func printUnaryOp(name string, n, result int) {
	fmt.Printf("%s(%d) = %d\n", name, n, result)
}

// category: output
// desc: print two labeled integer results
// imports: fmt
func printPair(label1 string, v1 int, label2 string, v2 int) {
	fmt.Printf("%s: %d\n%s: %d\n", label1, v1, label2, v2)
}

// category: output
// desc: print an integer expression and its computed value
// imports: fmt
func printEquation(expr string, value int) {
	fmt.Printf("%s = %d\n", expr, value)
}

// category: output
// desc: print a float64 expression and its computed value
// imports: fmt
func printFloatEquation(expr string, value float64) {
	fmt.Printf("%s = %.2f\n", expr, value)
}
