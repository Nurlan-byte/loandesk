package catalog

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestRegistryErrors(t *testing.T) {
	reg := NewRegistry(snapshot())
	if reg.Total() != 6 || reg.Available() != 4 {
		t.Fatalf("total %d, available %d, want 6 and 4", reg.Total(), reg.Available())
	}
	if holder, ok := reg.Holder(7); !ok || holder != EarlierLoan {
		t.Fatalf("Holder(7) = %q, %t", holder, ok)
	}

	steps := []struct {
		name string
		got  error
		want error
	}{
		{"borrow unknown", reg.Borrow(99, "ann"), ErrNotFound},
		{"borrow earlier loan", reg.Borrow(7, "ann"), ErrOnLoan},
		{"borrow id 0", reg.Borrow(0, "ann"), nil},
		{"borrow twice", reg.Borrow(0, "bob"), ErrOnLoan},
		{"return unknown", reg.Return(99, "ann"), ErrNotFound},
		{"return not on loan", reg.Return(42, "ann"), ErrNotBorrowed},
		{"return for someone else", reg.Return(0, "bob"), ErrNotBorrowed},
		{"return own book", reg.Return(0, "ann"), nil},
		{"borrow after return", reg.Borrow(0, "bob"), nil},
	}
	for _, s := range steps {
		if !errors.Is(s.got, s.want) {
			t.Errorf("%s: got %v, want %v", s.name, s.got, s.want)
		}
	}
	if holder, ok := reg.Holder(0); !ok || holder != "bob" {
		t.Errorf("Holder(0) = %q, %t, want bob", holder, ok)
	}
	if _, ok := reg.Holder(42); ok {
		t.Error("book 42 has a holder")
	}
	if reg.Available() != 3 {
		t.Errorf("available %d, want 3", reg.Available())
	}
}

func TestBorrowSameBook(t *testing.T) {
	const members = 100
	reg := NewRegistry([]Book{{0, "A", 0}})
	errs := make([]error, members)

	var wg sync.WaitGroup
	for i := range members {
		wg.Go(func() {
			errs[i] = reg.Borrow(0, fmt.Sprintf("member %d", i))
		})
	}
	wg.Wait()

	winners := 0
	for i, err := range errs {
		if err == nil {
			winners++
		} else if !errors.Is(err, ErrOnLoan) {
			t.Errorf("member %d: %v", i, err)
		}
	}
	if winners != 1 {
		t.Fatalf("%d members borrowed the book, want 1", winners)
	}
}
