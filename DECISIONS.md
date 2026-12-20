## Checkpoint – week 2 practice, 20.12.2026

Magzhan, SE-2512. Reviewer: Darkhan.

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

## 5. Checkpoint - Week 2 practice, 20.12.2026

Reviewer: Darkhan

### Summary

- Ping-pong: answered 2 cards correctly and judged 3 cards.
- Sabotage: found the bug in 2:53 with 3 hints.
- Bug: Deposit loses its star.
- Recall: 5 out of 5 answers correct.

### Official check

| Check | Result |
|---|---|
| go run, menu, go vet | Passed |
| Library errors | Passed |
| Shapes 3-4-5 | Passed |
| Bank edge cases | Passed |

### Code review

The clearest name is GetBalance because it clearly shows
that the method returns the current account balance.

The reviewer marked tmp as the least clear name because
it does not explain what value it stores.
In the submitted code, t is also a short name used
for transaction text.

### Requirements sweep

| ID | Requirement | Result |
|---|---|---|
| P1 | Four lowercase packages and one main package | OK |
| P2 | go run and go vet work correctly | OK |
| L1 | Correct Book struct | OK |
| L2 | Library map and constructor | OK |
| L3 | Duplicate book ID error | OK |
| L4 | Missing or borrowed book error | OK |
| L5 | ReturnBook error handling | OK |
| L6 | List available books | OK |
| L7 | Library menu | OK |
| S1 | Shape interface | OK |
| S2 | Four shapes and Heron's formula | OK |
| S3 | Area and perimeter with two decimals | OK |
| C1 | Employee interface | OK |
| C2 | Full-time and part-time employees | OK |
| C3 | Company map and constructor | OK |
| C4 | Duplicate employee ID error | OK |
| C5 | List employee details | OK |
| B1 | BankAccount struct | OK |
| B2 | Deposit validation | OK |
| B3 | Withdraw validation | OK |
| B4 | GetBalance method | OK |
| B5 | Successful transaction history | OK |
| B6 | Bank menu | OK |

### Ping-pong cards

| Card | Requirement | Result |
|---|---|---|
| go vet | P2 | Correct |
| The star that does not matter | L3 | Correct |

### Recall - My code from memory

1. Transaction field: Transactions []string.
2. Missing book error: book not found.
3. Pointer receiver methods: Deposit(), Withdraw() and Menu().
4. Shape type printing: fmt.Printf with %T.
5. Company map: map[uint64]Employee.

### What I changed after the checkpoint

During the checkpoint, I found a problem with the Deposit
pointer receiver in the sabotage exercise.
Without the star, the original balance does not change.
The original code already uses a pointer receiver and
rejects zero and negative amounts.
No changes were needed in the original Deposit method.
I updated the documentation with the checkpoint results.