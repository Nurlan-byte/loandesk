package catalog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

var header = []string{"id", "title", "loan_days"}

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

func (b Book) Available() bool {
	return b.LoanDays == 0
}

func LoadCSV(r io.Reader) ([]Book, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1

	first, err := cr.Read()
	if err == io.EOF {
		return nil, fmt.Errorf("line 1: missing header %s", strings.Join(header, ","))
	}
	if err != nil {
		return nil, readError(err)
	}
	if line, _ := cr.FieldPos(0); line != 1 || !slices.Equal(first, header) {
		return nil, fmt.Errorf("line 1: header must be %s", strings.Join(header, ","))
	}

	var books []Book
	firstSeen := make(map[int]int)
	for {
		record, err := cr.Read()
		if err == io.EOF {
			return books, nil
		}
		if err != nil {
			return nil, readError(err)
		}
		line, _ := cr.FieldPos(0)
		book, err := parseBook(record)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if seen, ok := firstSeen[book.ID]; ok {
			return nil, fmt.Errorf("line %d: duplicate id %d (first seen on line %d)", line, book.ID, seen)
		}
		firstSeen[book.ID] = line
		books = append(books, book)
	}
}

func parseBook(record []string) (Book, error) {
	if len(record) != len(header) {
		return Book{}, fmt.Errorf("want %d fields, got %d", len(header), len(record))
	}
	id, err := strconv.Atoi(record[0])
	if err != nil || id < 0 {
		return Book{}, fmt.Errorf("id must be a whole number of at least 0, got %q", record[0])
	}
	if strings.TrimSpace(record[1]) == "" {
		return Book{}, errors.New("title is empty")
	}
	days, err := strconv.Atoi(record[2])
	if err != nil || days < 0 {
		return Book{}, fmt.Errorf("loan_days must be a whole number of at least 0, got %q", record[2])
	}
	return Book{ID: id, Title: record[1], LoanDays: days}, nil
}

func readError(err error) error {
	var pe *csv.ParseError
	if errors.As(err, &pe) {
		return fmt.Errorf("line %d: %w", pe.Line, pe.Err)
	}
	return err
}

func Sequential(books []Book) int {
	count := 0
	for _, b := range books {
		if b.Available() {
			count++
		}
	}
	return count
}
