# Decisions

## 1. Map and slice

In library.go, a map helps find books by their ID.
It also helps check duplicate IDs.
In bank.go, a slice keeps transactions in order.
Using a slice for books would require a loop to find a book.
A map would not keep transaction history in order.

## 2. Pointer receiver

The Deposit method in bank.go uses a pointer receiver.
It changes the balance of the original account.
A value receiver would change only a copy.
The expected balance after depositing 1000 is 1000.

## 3. Employee interface

In company.go, both employee types have a GetDetails method.
The Employee interface contains this method.
ListEmployees calls GetDetails for each employee.
Go selects the correct method for each employee type.

## 4. Book order

I would add a slice called BookOrder to the Library struct.
It would store book IDs in the order they were added.
AddBook would append each new ID after checking duplicates.
ListAvailableBooks would loop through BookOrder and get
each book from the map.

## 5. Checkpoint

Self-check results will be added after running the program.
The checks include duplicate IDs, missing books, triangle
calculations and invalid bank operations.
The clearest and least clear names will also be reviewed.