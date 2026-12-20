# Assignment 1. Library loans in Go

Open this folder in a terminal with Go 1.26 or later. Read the assignment brief before editing.

1. Implement the missing parts of catalog/catalog.go and main.go.
2. Run `go test -v ./...`. The five supplied checks fail until you implement the missing behavior. They cover only part of the brief.
3. Run `go run .` and compare all 16 lines with expected.txt. The program must calculate the results. Do not read the expected output as input.
4. Run `go fmt ./...` and repeat the checks. Keep the supplied tests in your submission.

## Student notes

Replace these prompts with your own answers in English.

- **Name, group and repo:** Alikhan Zhambayev, SE-2517, https://github.com/Alikhan302025/go-assignment-1

- **How to run:**
  Open terminal in the `A1_Starter` folder (where `go.mod` is) and run:
  - `go run .`
  - `go test -v ./...`

- **Why I need both a slice and a map:**
  The slice (`books []Book`) keeps the books in the order I added them, because maps in Go don't keep order. The map (`index map[int]int`) saves each book's ID and its position in the slice, so I can find a book by ID right away without looping through the whole slice.

- **How I tell a missing ID from position 0:**
  I use `pos, ok := c.index[id]`. I check `!ok` instead of `pos == 0`, because the very first book in the slice is at index `0`.

- **Defer calls and why summary shows the final numbers:**
  In `main`, I put `defer fmt.Println("CLOSED")` first and `defer printSummary(&c)` second, before adding any books. Deferred calls run in reverse order when `main` finishes, so `printSummary` runs first and `CLOSED` prints last. I pass `&c` (a pointer), so when `printSummary` finally runs at the end, it reads the updated catalog after all `Add`, `Borrow` and `Return` calls are done.

- **Two extra checks:**
  1. Returning a book twice: book `42` ("Dune") is already available (`LoanDays: 0`) after the first return. I call `c.Return(42)` again. Expected: `"AVAILABLE"`, book stays at `LoanDays: 0`. Result: returns `"AVAILABLE"`, book didn't change.
  2. Borrowing a book that is already on loan with bad days: book `7` ("Solaris") is on loan with `LoanDays: 30`. I call `c.Borrow(7, 31)`. Expected: `"INVALID_DAYS"` because days are checked before loan status, and `LoanDays` stays `30`. Result: returns `"INVALID_DAYS"`, `LoanDays` is still `30`.

- **Sources and AI:**
  Sources and AI: Whenever I had trouble understanding certain aspects of the Go language, I turned to Gemini for clarification.
