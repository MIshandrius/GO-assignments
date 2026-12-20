package main

import (
	"errors"
	"fmt"

	"main/bank"
	"main/company"
	"main/shapes"
	"main/library"
)


//Library


func libraryMenu(){
	l := NewLibrary()

    for {
        fmt.Println("\n=== Library Management ===")
        fmt.Println("1. Add Book")
        fmt.Println("2. Borrow Book")
        fmt.Println("3. Return Book")
        fmt.Println("4. List Available Books")
        fmt.Println("0. Back")
        fmt.Print("Choose an option: ")

        var choice int
        fmt.Scan(&choice)

        switch choice {
        case 1:
            var id, title, author string

            fmt.Print("Enter book ID: ")
            fmt.Scan(&id)

            fmt.Print("Enter book title: ")
            fmt.Scan(&title)

            fmt.Print("Enter author name: ")
            fmt.Scan(&author)

            book := Book{
                ID:         id,
                Title:      title,
                Author:     author,
                IsBorrowed: false,
            }

            if err := l.AddBook(book); err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Book added successfully!")
            }

        case 2:
            var id string

            fmt.Print("Enter book ID to borrow: ")
            fmt.Scan(&id)

            if err := l.BorrowBook(id); err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Book borrowed successfully!")
            }

        case 3:
            var id string

            fmt.Print("Enter book ID to return: ")
            fmt.Scan(&id)

            if err := l.ReturnBook(id); err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Book returned successfully!")
            }

        case 4:
            fmt.Println("\n--- Available Books ---")

            books := l.ListAvailableBooks()

            if len(books) == 0 {
                fmt.Println("No available books.")
            }

        case 0:
            return

        default:
            fmt.Println("Invalid choice. Try again.")
        }
    }
}


//Shapes


func shapesMenu(){
	fmt.Println("\n--- Shapes ---")
	fmt.Println("1. Rectangle")
	fmt.Println("2. Circle")
	fmt.Println("3. Square")
	fmt.Println("4. Triangle")
	fmt.Println("0. Back")
	fmt.Print("Choose a shape: ")

	var choice int
	fmt.Scan(&choice)

	switch choice{
	case 1:
		var width, heigh, float64

		fmt.Print("Enter width: ")
		fmt.Scan(&width)

		fmt.Print("Enter height: ")
		fmt.Scan(&height)

		shape := shapes.Rectangle{Width: width, Height: height}

		fmt.Printf("Area: %.2f\n", shape.Area())
		fmt.Printf("Perimeter: %.2f\n", shape.Perimeter())

	case 2:
            var radius float64

            fmt.Print("Enter radius: ")
            fmt.Scan(&radius)

            shape := shapes.Circle{Radius: radius}

            fmt.Printf("Area: %.2f\n", shape.Area())
            fmt.Printf("Perimeter: %.2f\n", shape.Perimeter())

	case 3:
		var side float64

		fmt.Print("Enter side length: ")
		fmt.Scan(&side)

		shape := shapes.Square{Side: side}

		fmt.Printf("Area: %.2f\n", shape.Area())
		fmt.Printf("Perimeter: %.2f\n", shape.Perimeter())

	case 4:
		var a, b, c float64

		fmt.Print("Enter first side: ")
		fmt.Scan(&a)

		fmt.Print("Enter second side: ")
		fmt.Scan(&b)

		fmt.Print("Enter third side: ")
		fmt.Scan(&c)

		shape := shapes.Triangle{A: a, B: b, C: c}

		fmt.Printf("Area: %.2f\n", shape.Area())
		fmt.Printf("Perimeter: %.2f\n", shape.Perimeter())

	case 0:
		return

	default:
		fmt.Println("Invalid choice. Try again.")
	}
}


//Company


func companyMenu(){
	c := company.NewCompany()

    for {
        fmt.Println("\n--- Company ---")
        fmt.Println("1. Add Full-time Employee")
        fmt.Println("2. Add Part-time Employee")
        fmt.Println("3. List Employees")
        fmt.Println("0. Back")
        fmt.Print("Choose an option: ")

        var choice int
        fmt.Scan(&choice)

        switch choice {
        case 1:
            var id uint64
            var name string
            var salary float64

            fmt.Print("Enter employee ID: ")
            fmt.Scan(&id)

            fmt.Print("Enter employee name: ")
            fmt.Scan(&name)

            fmt.Print("Enter monthly salary: ")
            fmt.Scan(&salary)

            employee := company.FullTimeEmployee{
                ID:     id,
                Name:   name,
                Salary: salary,
            }

            if err := c.AddEmployee(id, employee); err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Employee added successfully!")
            }

        case 2:
            var id uint64
            var name string
            var rate, hours float64

            fmt.Print("Enter employee ID: ")
            fmt.Scan(&id)

            fmt.Print("Enter employee name: ")
            fmt.Scan(&name)

            fmt.Print("Enter hourly rate: ")
            fmt.Scan(&rate)

            fmt.Print("Enter hours worked: ")
            fmt.Scan(&hours)

            employee := company.PartTimeEmployee{
                ID:          id,
                Name:        name,
                HourlyRate:  rate,
                HoursWorked: hours,
            }

            if err := c.AddEmployee(id, employee); err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Employee added successfully!")
            }

        case 3:
            fmt.Println("\n--- Employee List ---")
            c.ListEmployees()

        case 0:
            return

        default:
            fmt.Println("Invalid choice. Try again.")
        }
    }
}


//Bank


func bankMenu(){
	var accountNumber string
    var holderName string
    var initialBalance float64

    fmt.Println("\n=== Create Bank Account ===")

    fmt.Print("Enter account number: ")
    fmt.Scan(&accountNumber)

    fmt.Print("Enter account holder name: ")
    fmt.Scan(&holderName)

    for {
        fmt.Print("Enter initial balance: ")
        fmt.Scan(&initialBalance)

        if initialBalance >= 0 {
            break
        }

        fmt.Println("Initial balance cannot be negative.")
    }

    account := bank.NewBankAccount(accountNumber, holderName, initialBalance)

    for {
        fmt.Println("\n--- Bank ---")
        fmt.Println("1. Deposit")
        fmt.Println("2. Withdraw")
        fmt.Println("3. Check Balance")
        fmt.Println("4. Transaction History")
        fmt.Println("0. Back")
        fmt.Print("Choose an option: ")

        var choice int
        fmt.Scan(&choice)

        switch choice {
        case 1:
            var amount float64

            fmt.Print("Enter deposit amount: ")
            fmt.Scan(&amount)

            if err := account.Deposit(amount); err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Deposit successful!")
            }

        case 2:
            var amount float64

            fmt.Print("Enter withdrawal amount: ")
            fmt.Scan(&amount)

            if err := account.Withdraw(amount); err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Withdrawal successful!")
            }

        case 3:
            fmt.Printf("Account holder: %s\n", account.HolderName)
            fmt.Printf("Account number: %s\n", account.AccountNumber)
            fmt.Printf("Current balance: %.2f\n", account.GetBalance())

        case 4:
            fmt.Println("\n--- Transaction History ---")
            account.ListTransactions()

        case 0:
            return

        default:
            fmt.Println("Invalid choice. Try again.")
        }
    }
}

