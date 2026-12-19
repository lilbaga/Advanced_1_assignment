# DECISIONS

## 1. Map for books, slice for transactions
In `library/library.go` the `Library` struct keeps books in `map[string]Book`
keyed by ID. This fits because I look up a book by its ID in `AddBook`,
`BorrowBook` and `ReturnBook`, and the check `_, exists := l.books[id]`
is one step instead of a loop. In `bank/bank.go` the `Transactions` field is
a slice because the history must keep the order of operations, and `append`
does that. If I swapped them, finding a book would need a loop over the whole
slice, and the bank history in a map would be printed in random order.

## 2. Pointer receiver
`Deposit` in `bank/bank.go` must have a pointer receiver (`*BankAccount`),
because it changes `Balance` and appends to `Transactions`. With a value
receiver Go passes a copy of the account, so the method changes the copy and
the original account stays the same.

## 3. Two kinds of employees in one map
In `company/company.go` the map is `map[uint64]Employee`, so it stores the
interface type, not a concrete struct. Both `FullTimeEmployee` and
`PartTimeEmployee` have the method `GetDetails()`, so both satisfy
`Employee`. `ListEmployees` only calls `GetDetails()` on each value, and Go
runs the method of the real type inside. This is why the output for
full-time and part-time employees is different, and `ListEmployees` has no
`if` or `switch` on the type.

## 4. Change request: books in the order they were added
A map does not remember the order of insertion, so I would add a new field
to the `Library` struct in `library/library.go`: a slice `order []string`
with book IDs. `NewLibrary` creates it, and `AddBook` appends the ID to it
after the book is stored successfully. `ListAvailableBooks` would loop over
`order`, take each book from the map and skip the borrowed ones. The map
stays for fast search by ID, and the slice gives the order. The `sort.Slice`
call would not be needed anymore.

## 5. Checkpoint
My reviewer was Aruzhan. They found [what exactly they found, or "no errors"].
The clearest name in my code was [name], because [why], and the least clear
was [name], because [why]. After the checkpoint I changed [what you changed]
in commit "[your commit message]". [If you changed nothing, write why.]