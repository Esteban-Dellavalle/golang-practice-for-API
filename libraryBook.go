package main

import "fmt"

type Book struct {
	title     string
	available bool
}

func (b *Book) Checkout() {
	if b.available == true {
		b.available = false
		fmt.Println("Book checked out")
	} else if b.available != true {
		fmt.Println("Book not available")
	}

}

func (b *Book) ReturnBook() {
	if b.available != true {
		b.available = true
		fmt.Println("Book returned")
	}

}

func (b Book) BookStatus() string {
	switch b.available {
	case true:
		return "Status of the book: Available"
	case false:
		return "Status of the book: Not available"
	}
	return ""
}
