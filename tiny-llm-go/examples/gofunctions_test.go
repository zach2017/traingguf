package gofunctions

import (
	"bytes"
	"io"
	"math"
	"os"
	"strings"
	"testing"
)

func withMockStdin(t *testing.T, input string, fn func()) string {
	t.Helper()
	oldStdin := os.Stdin
	oldStdout := os.Stdout

	rIn, wIn, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	_, _ = wIn.WriteString(input)
	_ = wIn.Close()

	os.Stdin = rIn
	os.Stdout = wOut
	defer func() {
		os.Stdin = oldStdin
		os.Stdout = oldStdout
		_ = rIn.Close()
		_ = rOut.Close()
	}()

	fn()
	_ = wOut.Close()

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, rOut)
	return buf.String()
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	oldStdout := os.Stdout
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = wOut
	defer func() {
		os.Stdout = oldStdout
		_ = rOut.Close()
	}()

	fn()
	_ = wOut.Close()

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, rOut)
	return buf.String()
}

func TestInputFunctions(t *testing.T) {
	var n int
	out := withMockStdin(t, "42\n", func() {
		n = readInt("Enter n: ")
	})
	if n != 42 || !strings.Contains(out, "Enter n: ") {
		t.Fatalf("readInt got (%d, %q)", n, out)
	}

	var f float64
	withMockStdin(t, "3.25\n", func() {
		f = readFloat("Enter f: ")
	})
	if math.Abs(f-3.25) > 1e-9 {
		t.Fatalf("readFloat got %v", f)
	}

	var s string
	withMockStdin(t, "gopher\n", func() {
		s = readString("Name: ")
	})
	if s != "gopher" {
		t.Fatalf("readString got %q", s)
	}

	var line string
	withMockStdin(t, "hello tiny llm\n", func() {
		line = readLine("Line: ")
	})
	if line != "hello tiny llm" {
		t.Fatalf("readLine got %q", line)
	}

	var a, b int
	withMockStdin(t, "7 9\n", func() {
		a, b = readTwoInts("a: ", "b: ")
	})
	if a != 7 || b != 9 {
		t.Fatalf("readTwoInts got (%d, %d)", a, b)
	}

	var fa, fb float64
	withMockStdin(t, "2.5 4.5\n", func() {
		fa, fb = readTwoFloats("a: ", "b: ")
	})
	if math.Abs(fa-2.5) > 1e-9 || math.Abs(fb-4.5) > 1e-9 {
		t.Fatalf("readTwoFloats got (%v, %v)", fa, fb)
	}

	var x, y, z int
	withMockStdin(t, "10 20 30\n", func() {
		x, y, z = readThreeInts("x: ", "y: ", "z: ")
	})
	if x != 10 || y != 20 || z != 30 {
		t.Fatalf("readThreeInts got (%d, %d, %d)", x, y, z)
	}

	var nums []int
	withMockStdin(t, "3 5 8\n", func() {
		nums = readIntSlice(3)
	})
	if len(nums) != 3 || nums[0] != 3 || nums[1] != 5 || nums[2] != 8 {
		t.Fatalf("readIntSlice got %v", nums)
	}
}

func TestMathFunctions(t *testing.T) {
	if got := add(3, 4); got != 7 {
		t.Errorf("add(3, 4) = %d, want 7", got)
	}
	if got := subtract(10, 3); got != 7 {
		t.Errorf("subtract(10, 3) = %d, want 7", got)
	}
	if got := multiply(6, 7); got != 42 {
		t.Errorf("multiply(6, 7) = %d, want 42", got)
	}
	if got := divide(20, 4); got != 5 {
		t.Errorf("divide(20, 4) = %d, want 5", got)
	}
	if got := divide(20, 0); got != 0 {
		t.Errorf("divide(20, 0) = %d, want 0", got)
	}
	if got := modulo(17, 5); got != 2 {
		t.Errorf("modulo(17, 5) = %d, want 2", got)
	}
	if got := modulo(17, 0); got != 0 {
		t.Errorf("modulo(17, 0) = %d, want 0", got)
	}
	if got := addFloat(1.5, 2.25); math.Abs(got-3.75) > 1e-9 {
		t.Errorf("addFloat = %v", got)
	}
	if got := subtractFloat(5.5, 2.0); math.Abs(got-3.5) > 1e-9 {
		t.Errorf("subtractFloat = %v", got)
	}
	if got := multiplyFloat(2.5, 4.0); math.Abs(got-10.0) > 1e-9 {
		t.Errorf("multiplyFloat = %v", got)
	}
	if got := divideFloat(9.0, 2.0); math.Abs(got-4.5) > 1e-9 {
		t.Errorf("divideFloat = %v", got)
	}
	if got := divideFloat(9.0, 0); got != 0 {
		t.Errorf("divideFloat(/0) = %v", got)
	}
	if got := square(7); got != 49 {
		t.Errorf("square(7) = %d", got)
	}
	if got := cube(3); got != 27 {
		t.Errorf("cube(3) = %d", got)
	}
	if got := power(2, 10); got != 1024 {
		t.Errorf("power(2, 10) = %d", got)
	}
	if got := absInt(-9); got != 9 {
		t.Errorf("absInt(-9) = %d", got)
	}
	if got := maxInt(3, 9); got != 9 {
		t.Errorf("maxInt(3, 9) = %d", got)
	}
	if got := minInt(3, 9); got != 3 {
		t.Errorf("minInt(3, 9) = %d", got)
	}
	if got := averageTwo(4, 9); math.Abs(got-6.5) > 1e-9 {
		t.Errorf("averageTwo = %v", got)
	}
	if got := averageThree(70, 80, 90); math.Abs(got-80.0) > 1e-9 {
		t.Errorf("averageThree = %v", got)
	}
	if got := rectArea(6, 4); got != 24 {
		t.Errorf("rectArea = %d", got)
	}
	if got := rectPerimeter(6, 4); got != 20 {
		t.Errorf("rectPerimeter = %d", got)
	}
	if got := triangleArea(10, 5); math.Abs(got-25.0) > 1e-9 {
		t.Errorf("triangleArea = %v", got)
	}
	if got := circleArea(2); math.Abs(got-4*math.Pi) > 1e-9 {
		t.Errorf("circleArea = %v", got)
	}
	if got := percentOf(20, 50); math.Abs(got-10.0) > 1e-9 {
		t.Errorf("percentOf = %v", got)
	}
	if got := factorial(5); got != 120 {
		t.Errorf("factorial = %d", got)
	}
	if got := sumRange(1, 10); got != 55 {
		t.Errorf("sumRange = %d", got)
	}
	if got := sumOfSquares(3, 4); got != 25 {
		t.Errorf("sumOfSquares = %d", got)
	}
	if got := linear(2, 5, 3); got != 13 {
		t.Errorf("linear = %d", got)
	}
	if got := celsiusToFahrenheit(100); math.Abs(got-212.0) > 1e-9 {
		t.Errorf("celsiusToFahrenheit = %v", got)
	}
	if got := hypotenuse(3, 4); math.Abs(got-5.0) > 1e-9 {
		t.Errorf("hypotenuse = %v", got)
	}
	if got := sumSlice([]int{2, 4, 6}); got != 12 {
		t.Errorf("sumSlice = %d", got)
	}
}

func TestOutputFunctions(t *testing.T) {
	if out := captureStdout(t, func() { printInt("Sum", 12) }); out != "Sum: 12\n" {
		t.Errorf("printInt = %q", out)
	}
	if out := captureStdout(t, func() { printFloat("Avg", 7.5) }); out != "Avg: 7.50\n" {
		t.Errorf("printFloat = %q", out)
	}
	if out := captureStdout(t, func() { printString("Name", "Ada") }); out != "Name: Ada\n" {
		t.Errorf("printString = %q", out)
	}
	if out := captureStdout(t, func() { printBinaryOp("+", 3, 4, 7) }); out != "3 + 4 = 7\n" {
		t.Errorf("printBinaryOp = %q", out)
	}
	if out := captureStdout(t, func() { printFloatOp("/", 9, 2, 4.5) }); out != "9.00 / 2.00 = 4.50\n" {
		t.Errorf("printFloatOp = %q", out)
	}
	if out := captureStdout(t, func() { printUnaryOp("square", 7, 49) }); out != "square(7) = 49\n" {
		t.Errorf("printUnaryOp = %q", out)
	}
	if out := captureStdout(t, func() { printPair("Area", 24, "Perimeter", 20) }); out != "Area: 24\nPerimeter: 20\n" {
		t.Errorf("printPair = %q", out)
	}
	if out := captureStdout(t, func() { printEquation("x + y", 12) }); out != "x + y = 12\n" {
		t.Errorf("printEquation = %q", out)
	}
	if out := captureStdout(t, func() { printFloatEquation("area", 12.5) }); out != "area = 12.50\n" {
		t.Errorf("printFloatEquation = %q", out)
	}
}
