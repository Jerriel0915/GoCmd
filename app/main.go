package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" and "os" imports in stage 1 (feel free to remove this!)
var _ = fmt.Fprint
var _ = os.Stdout

func main() {
	fmt.Fprint(os.Stdout, "$ ")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		text := scanner.Text()

		args := strings.Split(text, " ")
		switch args[0] {
		case "exit":
			os.Exit(0)
		case "echo":
			rest := strings.Join(args[1:], " ")
			fmt.Fprint(os.Stdout, rest+"\n")
		default:
			fmt.Fprint(os.Stdout, text+": command not found\n")
		}

		fmt.Fprint(os.Stdout, "$ ")
	}
}
