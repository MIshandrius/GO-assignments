package main

import "fmt"

func main(){
	var i int

	fmt.Println("Library")
	fmt.Println("1. 2. 3. 4.")

	fmt.Scan(&i)

	switch i{
	case 1:
		var b string
		fmt.Println("ID")
		fmt.Scan(&b)
		AddBook(b) id book
	case 2:
		BorrowBook() id book
	case 3:
		ReturnBook() ID Book
	case 4:
		ListAvailableBook() ID BOOK
	default:
	}
}

book := Book(ID: " ", Title:" ",Author: " ", isBorrowed: true)
type Book struct{
	ID string
	Title string
	Author string
	isBorrowed bool
}

type Library struct{
	Books : make(map[string]Book),

}

fucn newLibrary(){

}

func (Library) AddBook(b Book) error{
	if exists = l.book id exists{
		return error
	}

	if isBorrowed{
		return error
	}
}

func (Library) BorrowBook(book.ID) error{
	
}

func ReturnBook(book.ID){

}

func ListAvailableBook(){

}
