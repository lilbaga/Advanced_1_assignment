# Assignment 1 – Go Basics

Go module with four packages: `library`, `shapes`, `company`, `bank`.
`main.go` .

## Requirements
- Go installed (`go version` should work)

## How to run
From the `assignment1` in terminal:

```
go run .
```

## Project structure
```
assignment1/
├── go.mod
├── main.go
├── library/library.go
├── shapes/shapes.go
├── company/company.go
├── bank/bank.go
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Sample sessions
(The menu is printed again after each action)

### 1. Library
```
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 2
ID: B1
Book borrowed.
> 4
No available books.
```

### 2. Shapes
```
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

### 3. Company
```
=== Company ===
Error: employee with ID 1 already exists
Full-time | ID: 1 | Name: Aida | Monthly salary: 450000.00
Part-time | ID: 2 | Name: Timur | Rate: 2500.00 | Hours: 60.0 | Pay: 150000.00
```

### 4. Bank
```
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 1
Amount: 500
Deposit successful.
> 2
Amount: 1000
Error: insufficient funds: balance is 500.00
> 2
Amount: 200
Withdrawal successful.
> 3
Balance: 300.00
> 4
1. Deposit 500.00
2. Withdraw 200.00
```
