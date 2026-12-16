package library

import "fmt"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}
type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}
func (l *Library) AddBook(b Book) error {
	if _, ok := l.books[b.ID]; ok {
		return fmt.Errorf("book already exists")
	}
	l.books[b.ID] = b
	return nil
}
func (l *Library) BorrowBook(id string) error {
	b, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book not found")
	}
	if b.IsBorrowed {
		return fmt.Errorf("already borrowed")
	}
	b.IsBorrowed = true
	l.books[id] = b
	return nil
}
func (l *Library) ReturnBook(id string) error {
	b, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book not found")
	}
	if !b.IsBorrowed {
		return fmt.Errorf("book is not borrowed")
	}
	b.IsBorrowed = false
	l.books[id] = b
	return nil
}
func (l *Library) ListAvailableBooks() []Book {
	var books []Book
	for _, b := range l.books {
		if !b.IsBorrowed {
			books = append(books, b)
		}
	}
	return books
}
func (l *Library) Menu() {
	for {
		var choice string
		var id string
		var err error
		fmt.Println("1.Add 2.Borrow 3.Return 4.List 0.Back")
		if _, err := fmt.Scan(&choice); err != nil {
			return
		}
		switch choice {
		case "1":
			var b Book
			fmt.Print("ID: ")
			fmt.Scan(&b.ID)
			fmt.Print("Title: ")
			fmt.Scan(&b.Title)
			fmt.Print("Author: ")
			fmt.Scan(&b.Author)
			err = l.AddBook(b)
		case "2":
			fmt.Print("ID: ")
			fmt.Scan(&id)
			err = l.BorrowBook(id)
		case "3":
			fmt.Print("ID: ")
			fmt.Scan(&id)
			err = l.ReturnBook(id)
		case "4":
			for _, b := range l.ListAvailableBooks() {
				fmt.Println(b.ID, b.Title, b.Author)
			}
			continue
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
			continue
		}
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("Success")
		}
	}
}
