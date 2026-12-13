package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/yeskabyl/assignment1/bank"
	"github.com/yeskabyl/assignment1/company"
	"github.com/yeskabyl/assignment1/library"
	"github.com/yeskabyl/assignment1/shapes"
)

func main() {
	in := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println()
		fmt.Println("=== Assignment 1  ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")

		if !in.Scan() {
			fmt.Println()
			return
		}

		switch strings.TrimSpace(in.Text()) {
		case "1":
			library.Run(in)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.Run(in)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice, please try again.")
		}
	}
}
