package library

import (
	"bufio"
	"fmt"
	"strings"
)

func Run(in *bufio.Scanner) {
	lib := NewLibrary()

	for {
		fmt.Println()
		fmt.Println("=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")

		choice, ok := readLine(in, "> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			addBook(in, lib)
		case "2":
			id, ok := readLine(in, "ID: ")
			if !ok {
				return
			}
			printResult(lib.BorrowBook(id), "Book borrowed.")
		case "3":
			id, ok := readLine(in, "ID: ")
			if !ok {
				return
			}
			printResult(lib.ReturnBook(id), "Book returned.")
		case "4":
			listAvailable(lib)
		case "0":
			return
		default:
			fmt.Println("Unknown option, choose 0–4.")
		}
	}
}

func addBook(in *bufio.Scanner, lib *Library) {
	id, ok := readLine(in, "ID: ")
	if !ok {
		return
	}
	// Check the ID before asking for title and author,
	// so the user sees a duplicate error straight away.
	if _, exists := lib.books[id]; exists {
		fmt.Printf("Error: book with ID %s already exists\n", id)
		return
	}
	title, ok := readLine(in, "Title: ")
	if !ok {
		return
	}
	author, ok := readLine(in, "Author: ")
	if !ok {
		return
	}
	printResult(lib.AddBook(Book{ID: id, Title: title, Author: author}), "Book added.")
}

func listAvailable(lib *Library) {
	books := lib.ListAvailableBooks()
	if len(books) == 0 {
		fmt.Println("No available books.")
		return
	}
	for _, b := range books {
		fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
	}
}

func printResult(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(success)
}

func readLine(in *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !in.Scan() {
		return "", false
	}
	return strings.TrimSpace(in.Text()), true
}
