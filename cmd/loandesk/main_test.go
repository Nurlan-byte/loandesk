package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const booksPath = "../../books.csv"

const wantReport = `Loaded 12 books from ../../books.csv
Records 12
Sequential 7
Channel 7
Mutex 7
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 7, rejected 29
Available after simulation 0
Available after returns 7
`

func TestRunSameOutputForAnyWorkers(t *testing.T) {
	for _, workers := range []int{1, 2, 8} {
		var out strings.Builder
		if err := run(&out, booksPath, workers, 3); err != nil {
			t.Fatalf("%d workers: %v", workers, err)
		}
		if out.String() != wantReport {
			t.Errorf("%d workers: got\n%s\nwant\n%s", workers, out.String(), wantReport)
		}
	}
}

func TestRunFiveMembers(t *testing.T) {
	var out strings.Builder
	if err := run(&out, booksPath, 4, 5); err != nil {
		t.Fatal(err)
	}
	want := "Borrowed 7, rejected 53\nAvailable after simulation 0\nAvailable after returns 7\n"
	if !strings.HasSuffix(out.String(), want) {
		t.Errorf("got\n%s\nwant it to end with\n%s", out.String(), want)
	}
}

func TestRunErrors(t *testing.T) {
	dup := filepath.Join(t.TempDir(), "dup.csv")
	data := "id,title,loan_days\n7,Go,0\n8,Gin,0\n7,Chi,0\n"
	if err := os.WriteFile(dup, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name             string
		path             string
		workers, members int
		want             string
	}{
		{"no workers", booksPath, 0, 3, "-workers must be at least 1, got 0"},
		{"no members", booksPath, 1, 0, "-members must be at least 1, got 0"},
		{"duplicate id", dup, 1, 3, dup + ": line 4: duplicate id 7 (first seen on line 2)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := run(io.Discard, tt.path, tt.workers, tt.members)
			if err == nil || err.Error() != tt.want {
				t.Fatalf("got error %v, want %s", err, tt.want)
			}
		})
	}
	if err := run(io.Discard, "missing.csv", 1, 3); err == nil {
		t.Error("missing file: want an error")
	}
}
