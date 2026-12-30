package catalog

import (
	"fmt"
	"testing"
	"testing/synctest"
)

func snapshot() []Book {
	return []Book{
		{42, "A", 0}, {7, "B", 30}, {0, "C", 0},
		{18, "D", 5}, {23, "E", 0}, {51, "F", 0},
	}
}

func TestCountsAgree(t *testing.T) {
	tests := []struct {
		name  string
		books []Book
		want  int
	}{
		{"empty", nil, 0},
		{"all available", []Book{{1, "A", 0}, {2, "B", 0}, {3, "C", 0}}, 3},
		{"all on loan", []Book{{1, "A", 4}, {2, "B", 9}, {3, "C", 1}}, 0},
		{"only id 0", []Book{{0, "A", 0}}, 1},
		{"lecture snapshot", snapshot(), 4},
	}
	for _, tt := range tests {
		for _, workers := range []int{1, 2, 8} {
			t.Run(fmt.Sprintf("%s/%d workers", tt.name, workers), func(t *testing.T) {
				if got := Sequential(tt.books); got != tt.want {
					t.Errorf("Sequential = %d, want %d", got, tt.want)
				}
				if got := WithMutex(tt.books, workers); got != tt.want {
					t.Errorf("WithMutex = %d, want %d", got, tt.want)
				}
				report := Collect(Run(tt.books, workers, nil))
				if err := report.Verify(tt.books); err != nil {
					t.Errorf("Verify: %v", err)
				}
				if report.Records != len(tt.books) || report.Available != tt.want {
					t.Errorf("report has %d records and %d available, want %d and %d",
						report.Records, report.Available, len(tt.books), tt.want)
				}
			})
		}
	}
}

func TestVerifyRejects(t *testing.T) {
	books := []Book{{0, "A", 0}, {1, "B", 0}, {2, "C", 3}}
	tests := []struct {
		name   string
		report Report
	}{
		{"missing id", Report{Records: 2, Available: 2, Seen: map[int]int{0: 1, 1: 1}}},
		{"duplicate id", Report{Records: 4, Available: 3, Seen: map[int]int{0: 2, 1: 1, 2: 1}}},
		{"unknown id", Report{Records: 4, Available: 2, Seen: map[int]int{0: 1, 1: 1, 2: 1, 9: 1}}},
		{"wrong available count", Report{Records: 3, Available: 1, Seen: map[int]int{0: 1, 1: 1, 2: 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.report.Verify(books); err == nil {
				t.Fatal("Verify accepted a wrong report")
			}
		})
	}
}

func TestCancelWithoutReader(t *testing.T) {
	for _, workers := range []int{1, 2, 8} {
		t.Run(fmt.Sprintf("%d workers", workers), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				done := make(chan struct{})
				results := Run(snapshot(), workers, done)
				synctest.Wait()
				close(done)
				synctest.Wait()
				select {
				case r, ok := <-results:
					if ok {
						t.Fatalf("got %v after cancel, want a closed channel", r)
					}
				default:
					t.Fatal("results is still open after cancel")
				}
			})
		})
	}
}

func TestCancelAfterOneResult(t *testing.T) {
	for _, workers := range []int{1, 2, 8} {
		t.Run(fmt.Sprintf("%d workers", workers), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				done := make(chan struct{})
				results := Run(snapshot(), workers, done)
				if _, ok := <-results; !ok {
					t.Fatal("results closed before the first result")
				}
				close(done)
				for range results {
				}
			})
		})
	}
}

func TestRunPanicsWithoutWorkers(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic for 0 workers")
		}
	}()
	Run(snapshot(), 0, nil)
}

func TestWithMutexPanicsWithoutWorkers(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic for 0 workers")
		}
	}()
	WithMutex(snapshot(), 0)
}
