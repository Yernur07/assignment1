# Assignment 1 – Go Basics

A Go module with four small packages (`library`, `shapes`, `company`, `bank`) and a top-level menu in `main.go`.

## How to run

From the `assignment1` folder:

```
go run .
```

Main menu: `1` Library, `2` Shapes, `3` Company, `4` Bank, `0` Exit.

Checks: `gofmt -l .` and `go vet ./...` print nothing.

## Project structure

```
assignment1/
├── go.mod
├── main.go
├── library/   (book.go-style code in library.go, menu in menu.go)
├── shapes/    (shapes.go, demo.go)
├── company/   (company.go, demo.go)
├── bank/      (bank.go, menu.go)
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Exercise 1 – Library

Books are stored in a `map[string]Book` keyed by ID.

Sample session:

```
=== Library ===
1. Add book 2. Borrow 3. Return 4. List available 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: x
Author: y
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 2
ID: B1
Book borrowed.
> 2
ID: B1
Error: book B1 is already borrowed
> 4
No available books.
> 3
ID: B1
Book returned.
> 4
B1 | The Go Programming Language | Donovan
> 0
```

## Exercise 2 – Shapes

Four shapes implement the `Shape` interface and are printed in one loop.

```
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

## Exercise 3 – Company

Full-time and part-time employees share one `map[uint64]Employee`. The map order is random, so the two lines may appear in a different order.

```
Error: employee with ID 1 already exists
Full-time | ID: 1 | Name: Aida | Monthly salary: 2500.00
Part-time | ID: 2 | Name: Timur | Hourly rate: 12.50 | Hours worked: 80.0
```

## Exercise 4 – Bank

```
Account holder name: Yernur

=== Bank ===
1. Deposit 2. Withdraw 3. Balance 4. History 0. Back
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 1
Amount: 100
Deposit successful.
> 2
Amount: 150
Error: insufficient funds
> 2
Amount: 30
Withdrawal successful.
> 3
Balance: 70.00
> 4
1. Deposit: 100.00
2. Withdraw: 30.00
> 0
```