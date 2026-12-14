# DECISIONS

## 1. Why does each collection fit its job?

In `library/library.go`, the `Library` struct stores books in `map[string]Book`, using each book's ID as the key. This makes it straightforward for `AddBook`, `BorrowBook` and `ReturnBook` to find a particular book and check whether it exists. In `bank/bank.go`, `BankAccount` stores its `Transactions` in a `[]Transaction` because transactions form a history: each successful deposit or withdrawal is appended, and the order matters. If I used a slice for books, finding a book by ID would require searching through the slice; if I used a map for transactions, I would need to create keys and would lose the simple chronological append-and-loop behavior.

## 2. Which method needs a pointer receiver, and why?

The `Deposit` and `Withdraw` methods in `bank/bank.go` need pointer receivers, written as `func (a *BankAccount) ...`, because they change the account's `Balance` and append records to its `Transactions` slice. With a value receiver, the method would receive a copy of the `BankAccount`, so changes to the balance would not update the original account used by the menu. After a successful deposit, the balance displayed by `GetBalance` changes and the transaction appears in the history. Invalid deposits and withdrawals exceeding the available balance are rejected.

## 3. How does ListEmployees print the right details for each employee?

In `company/company.go`, the `Company` struct stores values as `Employee` in its `map[uint64]Employee`. Both `FullTimeEmployee` and `PartTimeEmployee` implement the `Employee` interface by providing their own `GetDetails() string` method. In `ListEmployees`, the code retrieves each employee from the map and calls `c.employees[id].GetDetails()` without checking its concrete type. Go dispatches that call to the method belonging to the actual value, so full-time employees show their monthly salary and part-time employees show their hourly rate, hours worked and calculated pay.

## 4. How would you list available books in the order they were added?

I would add an `order []string` field to the `Library` struct in `library/library.go`, alongside the existing `books map[string]Book`. In `AddBook`, I would append the new book's ID to `order` only after the duplicate-ID check succeeds and the book is added to the map. Then I would change `ListAvailableBooks` to loop through `order`, look up each ID in `books`, and append the book to the result only when `IsBorrowed` is false. This keeps the map for fast lookup while the slice records insertion order; I would also remove the current ID-based sorting because it would no longer represent the order in which books were added.

## 5. What did the checkpoint find, and what changed afterward?

At the checkpoint on 14 December 2026, the official checks passed: `go run` and `go vet ./...` worked, the Library rejected duplicate and missing book operations, the 3-4-5 triangle printed area 6.00 and perimeter 12.00, and the Bank rejected invalid operations while keeping only successful transactions. The reviewer found no issue that needed fixing, so I did not make a checkpoint-related code change. The checkpoint also confirmed that `listAvailable` was a clear function name because it describes exactly what the function does. One name I could make clearer is the `Type` field in `Transaction`, since a more specific name such as `OperationType` would communicate that it stores values like `Deposit` or `Withdraw`.

## Checkpoint – week 2 practice, 14.12.2026

Merey, SE-2531. Reviewer: Farkhat.

### Summary

- Ping-pong: answered 2 card(s) (✓ 1, ~ 1, ✗ 0), asked or judged 4.
- Sabotage: found the bug in 0:35, 0 hint(s) – Deposit loses its star.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                         |
| --- | -------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | no output in terminal                                                                                                        |
| 2   | Library errors       | Passed | Error: book with ID B1 already exists, Error: book X9 not found                                                              |
| 3   | Shapes 3-4-5         | Passed | Triangle   area: 6.00     perimeter: 12.00                                                                                   |
| 4   | Bank edge cases      | Passed | Error: amount must be greater than 0, Error: insufficient funds: balance is 100.00, 1. Deposit      100.00   balance: 100.00 |

- The clearest name, and why: listAvailable - it is the function that shows books available in library to borrow.
- The least clear name, and why: Type in Transaction - it is the types for operation: Deposit or Withdraw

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

Nothing found in class.

### Ping-pong cards I answered

| Card            | Req. | Topic              | Result | My prediction                                                                                                            | Did what A1 asks |
| --------------- | ---- | ------------------ | ------ | ------------------------------------------------------------------------------------------------------------------------ | ---------------- |
| Remove one star | B2   | Pointer receivers  | ~      | –                                                                                                                        | –                |
| go vet          | P2   | Packages and names | ✓      | main.go:25:16: fmt.Printf format %d has arg "x" of wrong type string PS C:\Users\admin\OneDrive\Desktop\AP1\assignment1> | –                |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                                                | Result |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions  []Transaction                                                                                              | ✓      |
| The exact error message when you borrow a book that does not exist.            | book %s not found                                                                                                        | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | *BankAccount                                                                                                             | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | The loop calls shapeName(s), which uses a type switch (switch s.(type)) to return the matching name for each shape.      | ✓      |
| Key type and value type of the map in Company.                                 | The key type is uint64 (the employee ID) and the value type is Employee (the interface). The map is map[uint64]Employee. | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)
