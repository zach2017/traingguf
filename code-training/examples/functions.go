// Training data for the code writer.
//
// Each function with "label:" lines is one example. The labels are the
// requests that should produce that function. Training types the "input:"
// lines into the finished program and checks that it prints the "output:"
// lines, in order.
//
// A "blank:" line names a number or a piece of text in the function that a
// request can change: "count to 20" puts 20 where countUp has 10. Training
// also runs the function with each number at its smallest and largest.
//
// A function with "piece: yes" is a piece. Its lines are written straight
// into main, once for every text in double quotes in a request. That is how
// new programs are written: say "Hi" then ask "Your name?" gives a main with
// two lines that are not stored anywhere. The pieces are at the end of this
// file.
//
// A piece can have a blank for a number next to its text, and its line can
// call a helper that takes inputs: say "Hi" 3 times is written as
// sayTimes("Hi", 3). The helpers sayTimes and sayCounted are with the other
// base helpers, below.
//
// Declarations without labels are the base helpers. They are added to a
// program only when a chosen function uses them.
//
// Your editor may mark these functions as unused. That is expected: the
// trainer copies them into programs.
package examples

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// keyboard reads what the user types.
var keyboard = bufio.NewReader(os.Stdin)

// ask prints a question and returns the line the user types. The program
// ends if there is nothing left to read.
func ask(question string) string {
	fmt.Print(question)
	line, err := keyboard.ReadString('\n')
	if err != nil && line == "" {
		fmt.Println()
		os.Exit(0)
	}
	return strings.TrimSpace(line)
}

// askNumber asks until the user types a whole number.
func askNumber(question string) int {
	for {
		number, err := strconv.Atoi(ask(question))
		if err == nil {
			return number
		}
		fmt.Println("Please type a whole number, such as 42.")
	}
}

// answer holds the last line the user typed when a piece asked a question.
var answer string

// sayTimes prints a text a number of times. It has two inputs: the text,
// and how many times to print it.
func sayTimes(text string, times int) {
	for count := 1; count <= times; count++ {
		fmt.Println(text)
	}
}

// sayCounted prints a text a number of times and puts the count in front
// of each line, so the lines start with 1, 2, 3 and so on.
func sayCounted(text string, times int) {
	for count := 1; count <= times; count++ {
		fmt.Println(count, text)
	}
}

// sayHello prints a greeting.
//
// label: say hello
// label: print hello world
// label: write a hello world program
// label: show a greeting on the screen
// label: display a welcome message
// blank: "Hello, world!"
// output: Hello, world!
func sayHello() {
	fmt.Println("Hello, world!")
}

// countUp prints the whole numbers from a first number up to a last
// number, one per line.
//
// label: count from 1 to 10
// label: print the numbers one to ten
// label: show a list of numbers from 1 up to 10
// label: count to ten
// label: counting numbers
// blank: 1
// blank: 10
// output: 1
// output: 10
func countUp() {
	for number := 1; number <= 10; number++ {
		fmt.Println(number)
	}
}

// printTriangle draws a triangle of stars, one more star on each row.
//
// label: print a triangle of stars
// label: draw a triangle made of stars
// label: show a star pattern
// label: print a pyramid shape with asterisks
// blank: 5 min 1 max 40
// output: *
// output: *****
func printTriangle() {
	for row := 1; row <= 5; row++ {
		fmt.Println(strings.Repeat("*", row))
	}
}

// showDateAndTime prints today's date and the current time.
//
// label: print the current date and time
// label: show what time it is now
// label: display today's date
// label: what is the time
// label: tell me the date
// output: Today is
// output: The time is
func showDateAndTime() {
	now := time.Now()
	fmt.Println("Today is", now.Format("Monday, 2 January 2006"))
	fmt.Println("The time is", now.Format("15:04"))
}

// greetByName asks for a name and says hello to that person.
//
// label: ask for a name and say hello
// label: greet the user by name
// label: read the user's name and print a greeting
// label: what is your name
// label: ask who the person is and welcome them
// input: Ada
// output: Hello, Ada!
func greetByName() {
	name := ask("What is your name? ")
	fmt.Printf("Hello, %s!\n", name)
}

// addTwoNumbers asks for two whole numbers and prints their sum.
//
// label: ask for two numbers and print their sum
// label: add two numbers typed by the user
// label: read two numbers and show the total
// label: sum of two numbers
// label: adding numbers together
// input: 3
// input: 4
// output: 3 + 4 = 7
func addTwoNumbers() {
	first := askNumber("First number: ")
	second := askNumber("Second number: ")
	fmt.Printf("%d + %d = %d\n", first, second, first+second)
}

// printTimesTable asks for a number and prints its times table up to 10.
//
// label: ask for a number and print its times table
// label: show the multiplication table for a number
// label: multiply a number by 1 to 10
// label: print a times table
// input: 7
// output: 7 x 1 = 7
// output: 7 x 10 = 70
func printTimesTable() {
	number := askNumber("Which times table? ")
	for step := 1; step <= 10; step++ {
		fmt.Printf("%d x %d = %d\n", number, step, number*step)
	}
}

// checkEvenOrOdd asks for a whole number and says whether it is even or odd.
//
// label: ask for a number and say if it is even or odd
// label: check whether a number is even
// label: is the number odd or even
// label: tell me if a number is odd
// input: 9
// output: 9 is odd
func checkEvenOrOdd() {
	number := askNumber("Type a whole number: ")
	if number%2 == 0 {
		fmt.Println(number, "is even.")
	} else {
		fmt.Println(number, "is odd.")
	}
}

// reverseText asks for some text and prints it backwards.
//
// label: ask for a word and print it backwards
// label: reverse the text the user types
// label: read a sentence and show it in reverse
// label: spell a word backwards
// input: hello
// output: olleh
func reverseText() {
	letters := []rune(ask("Type some text: "))
	for left, right := 0, len(letters)-1; left < right; left, right = left+1, right-1 {
		letters[left], letters[right] = letters[right], letters[left]
	}
	fmt.Println(string(letters))
}

// countWords asks for a sentence and prints how many words it has.
//
// label: ask for a sentence and count the words
// label: count how many words the user types
// label: read a line of text and print the number of words
// label: word count
// input: the quick brown fox
// output: Number of words: 4
func countWords() {
	sentence := ask("Type a sentence: ")
	fmt.Println("Number of words:", len(strings.Fields(sentence)))
}

// convertCelsius asks for a temperature in Celsius and prints it in Fahrenheit.
//
// label: convert celsius to fahrenheit
// label: ask for a temperature and convert it to fahrenheit
// label: change degrees celsius into fahrenheit
// label: temperature converter
// input: 100
// output: 212.0°F
func convertCelsius() {
	celsius, err := strconv.ParseFloat(ask("Temperature in Celsius: "), 64)
	if err != nil {
		fmt.Println("That is not a number.")
		return
	}
	fmt.Printf("%.1f°C is %.1f°F\n", celsius, celsius*9/5+32)
}

// echoUntilQuit repeats every line the user types until they type quit.
//
// label: repeat what the user types until they type quit
// label: echo every line back
// label: keep reading lines and print each one
// label: copy my input to the screen until I say stop
// input: hello
// input: quit
// output: You typed: hello
// output: Goodbye!
func echoUntilQuit() {
	for {
		line := ask("Type something (or quit): ")
		if line == "quit" {
			fmt.Println("Goodbye!")
			return
		}
		fmt.Println("You typed:", line)
	}
}

// sayText prints one line of text.
//
// piece: yes
// label: say "Hello"
// label: print "Hello"
// label: show "Hello" on the screen
// label: display the message "Hello"
// label: write the line "Hello"
// label: tell the user "Hello"
// label: echo "Hello"
// blank: "Hello"
// output: Hello
func sayText() {
	fmt.Println("Hello")
}

// askText asks a question, waits for the user to type a line, and remembers
// it as the answer.
//
// piece: yes
// label: ask "What is your name?"
// label: ask the user "What is your name?"
// label: ask the question "What is your name?"
// label: prompt the user with "What is your name?"
// label: get the user's reply to "What is your name?"
// blank: "What is your name?"
// input: Ada
// output: What is your name?
func askText() {
	answer = ask("What is your name?" + " ")
}

// sayAnswer prints a text followed by the last answer the user typed.
//
// piece: yes
// label: say "Hello," with the answer
// label: say "Hello," and the answer
// label: print "Hello," and what they answered
// label: show "Hello," followed by the answer
// label: answer back with "Hello,"
// blank: "Hello,"
// output: Hello,
func sayAnswer() {
	fmt.Println("Hello,", answer)
}

// sayTextTimes prints a text a number of times. Its line is a call with two
// inputs, and both come from the request.
//
// piece: yes
// label: say "Hello" 3 times
// label: print "Hello" 3 times
// label: repeat "Hello" 3 times
// label: show "Hello" 3 times
// label: write the line "Hello" 3 times
// label: "Hello" 3 times
// label: 3 times say "Hello"
// blank: "Hello"
// blank: 3 min 1
// output: Hello
// output: Hello
// output: Hello
func sayTextTimes() {
	sayTimes("Hello", 3)
}

// sayTextCounted prints a text a number of times with the count in front of
// each line.
//
// piece: yes
// label: count "Hello" 3 times
// label: say "Hello" 3 times with the count
// label: print "Hello" 3 times and number each line
// label: number the lines and print "Hello" 3 times
// label: show "Hello" 3 times with a count in front
// label: print "Hello" 3 times and count each one
// label: print "Hello" 3 times numbered
// blank: "Hello"
// blank: 3 min 1
// output: 1 Hello
// output: 2 Hello
// output: 3 Hello
func sayTextCounted() {
	sayCounted("Hello", 3)
}

// sayTextNumber prints a text followed by a number from the request.
//
// piece: yes
// label: print "Total:" 5
// label: say "Total:" and the number 5
// label: show "Total:" with the number 5
// label: print "Total:" followed by 5
// label: write "Total:" then the value 5
// label: display "Total:" and 5
// blank: "Total:"
// blank: 5 max 1000000
// output: Total: 5
func sayTextNumber() {
	fmt.Println("Total:", 5)
}

// sayAnswerTimes prints a text and the last answer the user typed, a number
// of times. The first input of sayTimes is put together from the text and
// the answer.
//
// piece: yes
// label: say "Hello," with the answer 3 times
// label: say "Hello," and the answer 3 times
// label: print "Hello," and what they answered 3 times
// label: repeat "Hello," with the answer 3 times
// label: show "Hello," followed by the answer 3 times
// blank: "Hello,"
// blank: 3 min 1
// output: Hello,
// output: Hello,
// output: Hello,
func sayAnswerTimes() {
	sayTimes("Hello,"+" "+answer, 3)
}
