package catalog

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

type Finder interface {
	Lookup(id int) (Book, bool)
}

type Catalog struct {
	books []Book
	index map[int]int
}

func (c *Catalog) Add(id int, title string) bool {
	if c.index == nil {
		c.index = make(map[int]int)
	}
	if _, exists := c.index[id]; exists {
		return false
	}

	if id < 0 || title == "" {
		return false
	}

	pos := len(c.books)
	c.books = append(c.books, Book{
		ID:       id,
		Title:    title,
		LoanDays: 0,
	})
	c.index[id] = pos
	return true
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	// так получается в c.index[id] у нас дает два значения сам айди в слайсе и булевое
	pos, ok := c.index[id]
	if !ok {
		return Book{}, false
	}
	return c.books[pos], true
	//return Book{}, false
}

func (c *Catalog) Books() []Book {
	result := make([]Book, len(c.books))
	copy(result, c.books)
	return result
	//return nil
}

func ValidPeriod(days int) bool {
	if days >= 1 && days <= 30 {
		return true
	}
	return false
}

func (c *Catalog) Borrow(id, days int) string {
	pos, ok := c.index[id]
	if !ok {
		return "MISSING"
	}
	if !ValidPeriod(days) {
		return "INVALID_DAYS"
	}
	if c.books[pos].LoanDays != 0 {
		return "ON_LOAN"
	}
	c.books[pos].LoanDays = days
	return "OK"
}

func (c *Catalog) Return(id int) string {
	pos, ok := c.index[id]
	if !ok {
		return "MISSING"
	}
	if c.books[pos].LoanDays == 0 {
		return "AVAILABLE"
	}
	c.books[pos].LoanDays = 0
	return "OK"
}
