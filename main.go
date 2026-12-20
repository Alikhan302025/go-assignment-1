package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

func describe(f catalog.Finder, id int) string {
	b, ok := f.Lookup(id)
	if !ok {
		return fmt.Sprintf("%d MISSING", id)
	}
	if b.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", b.ID, b.Title)
	}
	return fmt.Sprintf("%d %s LOAN %d", b.ID, b.Title, b.LoanDays)
}

func printSummary(c *catalog.Catalog) {
	books := c.Books()
	available := 0
	onLoan := 0
	for _, b := range books {
		if b.LoanDays == 0 {
			available++
		} else {
			onLoan++
		}
	}
	fmt.Printf("TOTAL %d AVAILABLE %d ON_LOAN %d\n", len(books), available, onLoan)
}

func main() {
	var c catalog.Catalog

	defer fmt.Println("CLOSED")
	defer printSummary(&c)

	addRequests := []struct {
		id    int
		title string
	}{
		{42, "Dune"},
		{7, "Solaris"},
		{42, "Other"},
		{0, "Dune"},
	}
	for _, req := range addRequests {
		fmt.Printf("ADD %d %t\n", req.id, c.Add(req.id, req.title))
	}

	borrowRequests := []struct {
		id   int
		days int
	}{
		{42, 14},
		{42, 7},
		{7, 0},
		{99, 10},
		{7, 30},
	}
	for _, req := range borrowRequests {
		fmt.Printf("BORROW %d %d %s\n", req.id, req.days, c.Borrow(req.id, req.days))
	}

	fmt.Printf("RETURN 42 %s\n", c.Return(42))

	for _, b := range c.Books() {
		fmt.Println(describe(&c, b.ID))
	}
	fmt.Println(describe(&c, 99))
}
