package catalog

import (
	"errors"
	"fmt"
	"testing"
)

func TestSimulate(t *testing.T) {
	var books []Book
	var ids []int
	for i := range 12 {
		b := Book{ID: i, Title: fmt.Sprintf("Book %d", i)}
		if i >= 7 {
			b.LoanDays = i
		}
		books = append(books, b)
		ids = append(ids, i)
	}

	for _, n := range []int{1, 3, 8} {
		t.Run(fmt.Sprintf("%d members", n), func(t *testing.T) {
			var members []string
			for i := range n {
				members = append(members, fmt.Sprintf("member %d", i))
			}
			reg := NewRegistry(books)
			outcomes := Simulate(reg, members, ids)

			tried := make(map[string]int)
			holders := make(map[int]string)
			for _, o := range outcomes {
				tried[fmt.Sprintf("%s, book %d", o.Member, o.BookID)]++
				if o.Err != nil {
					if !errors.Is(o.Err, ErrOnLoan) {
						t.Errorf("%s, book %d: %v", o.Member, o.BookID, o.Err)
					}
					continue
				}
				if other, ok := holders[o.BookID]; ok {
					t.Errorf("book %d lent to %s and %s", o.BookID, other, o.Member)
				}
				holders[o.BookID] = o.Member
			}

			attempts := n * len(ids)
			if len(outcomes) != attempts || len(tried) != attempts {
				t.Errorf("%d outcomes, %d different attempts, want %d", len(outcomes), len(tried), attempts)
			}
			for _, b := range books {
				want := EarlierLoan
				if b.Available() {
					want = holders[b.ID]
				}
				if got, ok := reg.Holder(b.ID); !ok || got != want {
					t.Errorf("holder of book %d is %q, want %q", b.ID, got, want)
				}
			}

			s := Summarize(outcomes)
			if s.Borrowed != 7 || s.Rejected != attempts-7 {
				t.Errorf("borrowed %d, rejected %d, want 7 and %d", s.Borrowed, s.Rejected, attempts-7)
			}
			sum := 0
			for _, count := range s.PerMember {
				sum += count
			}
			if sum != 7 {
				t.Errorf("PerMember adds up to %d, want 7", sum)
			}
		})
	}
}
