package library

import (
	"errors"
	"fmt"
	"sort"
)

// L1: Book struct with fields ID (string), Title, Author and IsBorrowed (bool)
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// L2: Library struct that stores books in a map[string]Book keyed by ID
type Library struct {
	books map[string]Book
}

// L2: constructor NewLibrary() *Library
func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

// L3: AddBook(b Book) error – returns an error if a book with the same ID already exists
func (l *Library) AddBook(b Book) error {
	if b.ID == "" {
		return errors.New("book ID must not be empty")
	}
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

// L4: BorrowBook(id string) error – returns an error if the book does not exist or is already borrowed
func (l *Library) BorrowBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if b.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	// The map holds copies of Book, so change the copy and store it back.
	b.IsBorrowed = true
	l.books[id] = b
	return nil
}

// L5: ReturnBook(id string) error – returns an error if the book does not exist or is not borrowed
func (l *Library) ReturnBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !b.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	b.IsBorrowed = false
	l.books[id] = b
	return nil
}

// ListAvailableBooks() []Book – returns only the books that are not borrowed
func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, b := range l.books {
		if !b.IsBorrowed {
			available = append(available, b)
		}
	}
	sort.Slice(available, func(i, j int) bool {
		return available[i].ID < available[j].ID
	})
	return available
}
