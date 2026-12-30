package catalog

import (
	"errors"
	"sync"
)

var (
	ErrNotFound    = errors.New("book not found")
	ErrOnLoan      = errors.New("book is already on loan")
	ErrNotBorrowed = errors.New("book is not on loan to this member")
)

const EarlierLoan = "(earlier loan)"

type Registry struct {
	books map[int]bool

	// mu protects loans, the map from book ID to the current holder.
	// books never changes after NewRegistry, so it needs no lock.
	mu    sync.Mutex
	loans map[int]string
}

func NewRegistry(books []Book) *Registry {
	r := &Registry{
		books: make(map[int]bool),
		loans: make(map[int]string),
	}
	for _, b := range books {
		r.books[b.ID] = true
		if b.LoanDays > 0 {
			r.loans[b.ID] = EarlierLoan
		}
	}
	return r
}

func (r *Registry) Borrow(id int, member string) error {
	if !r.books[id] {
		return ErrNotFound
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, onLoan := r.loans[id]; onLoan {
		return ErrOnLoan
	}
	r.loans[id] = member
	return nil
}

func (r *Registry) Return(id int, member string) error {
	if !r.books[id] {
		return ErrNotFound
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	holder, onLoan := r.loans[id]
	if !onLoan || holder != member {
		return ErrNotBorrowed
	}
	delete(r.loans, id)
	return nil
}

func (r *Registry) Holder(id int) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	holder, onLoan := r.loans[id]
	return holder, onLoan
}

func (r *Registry) Available() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.books) - len(r.loans)
}

func (r *Registry) Total() int {
	return len(r.books)
}
