## Checkpoint – week 2 practice, 20.12.2026

Magzhan, SE-2512. Reviewer: Darkhan.

### Summary

- Ping-pong: answered 2 card(s) (✓ 2, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 2:53, 3 hint(s) – Deposit loses its star.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: GetBalance – explicitly returns the current account balance
- The least clear name, and why: tmp – too generic, does not show what value or error it holds

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

- [ ] B3 – Deposit accepts 0 or negative amounts instead of returning an error _(Sabotage hunt)_

### Ping-pong cards I answered

| Card                          | Req. | Topic              | Result | My prediction                                                            | Did what A1 asks |
| ----------------------------- | ---- | ------------------ | ------ | ------------------------------------------------------------------------ | ---------------- |
| go vet                        | P2   | Packages and names | ✓      | First go vet ./... run after that adding fmt.Printf("%d\n", "x") to main | –                |
| The star that does not matter | L3   | Pointer receivers  | ✓      | –                                                                        | –                |

### Recall – my code from memory

| Question                                                                       | My answer                                                             | Result |
| ------------------------------------------------------------------------------ | --------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []string                                                 | ✓      |
| The exact error message when you borrow a book that does not exist.            | book not found                                                        | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit(), Withdraw() and Menu() use a pointer receiver *BankAccount. | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | Using fmt.Printf with the %T format specifier.                        | ✓      |
| Key type and value type of the map in Company.                                 | map[uint64]Employee — key type is uint64, value type is Employee.     | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)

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
During the checkpoint, removing the star from the receiver
caused the original balance to stay unchanged.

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
It would only display books that are not borrowed.
