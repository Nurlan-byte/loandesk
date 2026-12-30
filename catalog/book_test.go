package catalog

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestLoadCSV(t *testing.T) {
	input := "id,title,loan_days\n42,The Gopher's Handbook,0\n0,\"Data, Structures\",5\n"
	got, err := LoadCSV(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	want := []Book{{42, "The Gopher's Handbook", 0}, {0, "Data, Structures", 5}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestBooksFile(t *testing.T) {
	f, err := os.Open("../books.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	books, err := LoadCSV(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 12 || Sequential(books) != 7 {
		t.Fatalf("%d books, %d available, want 12 and 7", len(books), Sequential(books))
	}
}

func TestLoadCSVRejects(t *testing.T) {
	const head = "id,title,loan_days\n"
	tests := []struct {
		name, input, want string
	}{
		{"empty file", "", "line 1: missing header"},
		{"wrong header", "id,name,loan_days\n1,Go,0\n", "line 1: header must be"},
		{"no header", "1,Go,0\n", "line 1: header must be"},
		{"id not a number", head + "x,Go,0\n", "line 2: id must be"},
		{"id not whole", head + "1.5,Go,0\n", "line 2: id must be"},
		{"negative id", head + "1,Go,0\n-1,Go,0\n", "line 3: id must be"},
		{"empty title", head + "1,,0\n", "line 2: title is empty"},
		{"negative loan days", head + "1,Go,-1\n", "line 2: loan_days must be"},
		{"loan days not a number", head + "1,Go,soon\n", "line 2: loan_days must be"},
		{"too few fields", head + "1,Go,0\n2,Go\n", "line 3: want 3 fields, got 2"},
		{"too many fields", head + "1,Go,0,9\n", "line 2: want 3 fields, got 4"},
		{"duplicate id", head + "7,Go,0\n8,Gin,0\n7,Chi,0\n", "line 4: duplicate id 7 (first seen on line 2)"},
		{"duplicate after blank line", head + "7,Go,0\n\n7,Chi,0\n", "line 4: duplicate id 7 (first seen on line 2)"},
		{"broken quotes", head + "1,G\"o,0\n", "line 2: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			books, err := LoadCSV(strings.NewReader(tt.input))
			if err == nil {
				t.Fatalf("got %v, want an error", books)
			}
			if !strings.HasPrefix(err.Error(), tt.want) {
				t.Fatalf("got error %q, want prefix %q", err, tt.want)
			}
		})
	}
}
