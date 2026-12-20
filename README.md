# Design Decisions

## 1. Library Management
- Used a map to store books by their unique IDs.
- Used a struct to represent each book.
- Used methods to add, borrow, return, and list books.
- Used errors to handle cases such as missing books or books that are already borrowed.

## 2. Shapes
- Created a Shape interface with Area() and Perimeter() methods.
- Implemented the interface for Rectangle, Circle, Square, and Triangle.
- Used the math package for circle calculations.

## 3. Company Management
- Created an Employee interface with a GetDetails() method.
- Implemented FullTimeEmployee and PartTimeEmployee.
- Used a map to store employees by ID.
- Used the interface to display different employee types.

## 4. Bank Management
- Created a BankAccount struct to store account information.
- Used a slice to store transaction history.
- Used pointer receivers for Deposit() and Withdraw() because these methods modify the account balance.
- Added validation for invalid amounts and insufficient funds.

## 5. General Decisions
- Divided the project into separate packages to organize the code.
- Used a main menu to allow users to select exercises.
- Used fmt.Scan() for basic console input.
