package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	countWords()
}

// countWords asks for a sentence and prints how many words it has.
func countWords() {
	sentence := ask("Type a sentence: ")
	fmt.Println("Number of words:", len(strings.Fields(sentence)))
}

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
