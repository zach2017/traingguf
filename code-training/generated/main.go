package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	echoUntilQuit()
}

// echoUntilQuit repeats every line the user types until they type quit.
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
