package library

import (
	"errors"
	"fmt"
)


type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.Books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	} else {
		

		
	}

	l.Books[b.ID] = b

	return nil

}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if book.IsBorrowed {
		return errors.New("book is already borrowed")
	}

	book.IsBorrowed = true
	l.Books[id] = book

	return nil

}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if !book.IsBorrowed {
		return errors.New("book is not borrowed")
	}

	book.IsBorrowed = false
	l.Books[id] = book

	return nil

}

func (l *Library) ListAvailableBooks() []Book {
    var available []Book

    for _, book := range l.Books {
        if !book.IsBorrowed {
            available = append(available, book)
        }
    }

    return available
}

func main(){
	l := NewLibrary()
	for{
		
		fmt.Println("Welcome to library")
		fmt.Println("Choose operation: 1.AddBook  2.BorrowBook  3.Return Book  4.List books")

		var n int

		fmt.Scan(&n)

		switch n{
		case 1:
			fmt.Println("Please enter ID")

			var a string
			fmt.Scan(&a)

			fmt.Println("Title")

			var sc string
			fmt.Scan(&sc)

			fmt.Println("Author")

			var s string
			fmt.Scan(&s)

			err := l.AddBook(Book{
				ID:         a,
				Title:      sc,
				Author:     s,
				IsBorrowed: false,
			})

			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book successfully added!")
			}
		
		
		case 2:
			fmt.Println("Please enter ID")
			var a string
			fmt.Scan(&a)
			l.BorrowBook(a)
		
		case 3:
			fmt.Println("Please enter ID")
			var a string
			fmt.Scan(&a)
			l.ReturnBook(a)
		
		case 4:
			fmt.Println("\n--- Available Books ---")

			books := l.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			} else {
				for _, book := range books {
					fmt.Printf("ID: %s | Title: %s | Author: %s\n",
						book.ID, book.Title, book.Author)
				}
			}
		
		default:
			fmt.Println("Please choose listed ops")
		}
	}
}

