package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Nurlan-byte/loandesk/catalog"
)

func main() {
	file := flag.String("file", "books.csv", "catalog CSV file")
	workers := flag.Int("workers", 4, "number of counting workers")
	members := flag.Int("members", 3, "number of members in the simulation")
	flag.Parse()

	if err := run(os.Stdout, *file, *workers, *members); err != nil {
		fmt.Fprintln(os.Stderr, "loandesk:", err)
		os.Exit(1)
	}
}

func run(w io.Writer, path string, workers, members int) error {
	if workers < 1 {
		return fmt.Errorf("-workers must be at least 1, got %d", workers)
	}
	if members < 1 {
		return fmt.Errorf("-members must be at least 1, got %d", members)
	}
	books, err := load(path)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "Loaded %d books from %s\n", len(books), path)

	if err := count(w, books, workers); err != nil {
		return err
	}

	cancelledRun(books, workers)
	fmt.Fprintln(w, "Cancelled run stopped")

	return simulate(w, books, members)
}

func load(path string) ([]catalog.Book, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	books, err := catalog.LoadCSV(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return books, nil
}

func count(w io.Writer, books []catalog.Book, workers int) error {
	report := catalog.Collect(catalog.Run(books, workers, nil))
	sequential := catalog.Sequential(books)
	mutex := catalog.WithMutex(books, workers)

	fmt.Fprintf(w, "Records %d\n", report.Records)
	fmt.Fprintf(w, "Sequential %d\n", sequential)
	fmt.Fprintf(w, "Channel %d\n", report.Available)
	fmt.Fprintf(w, "Mutex %d\n", mutex)

	if report.Available != sequential || mutex != sequential {
		return fmt.Errorf("counts disagree: sequential %d, channel %d, mutex %d", sequential, report.Available, mutex)
	}
	if err := report.Verify(books); err != nil {
		return err
	}
	fmt.Fprintln(w, "Every ID seen once: true")
	return nil
}

func cancelledRun(books []catalog.Book, workers int) {
	done := make(chan struct{})
	results := catalog.Run(books, workers, done)
	<-results
	close(done)
	for range results {
	}
}

func simulate(w io.Writer, books []catalog.Book, members int) error {
	var names []string
	for i := range members {
		names = append(names, fmt.Sprintf("member %d", i+1))
	}
	var ids []int
	for _, b := range books {
		ids = append(ids, b.ID)
	}

	reg := catalog.NewRegistry(books)
	outcomes := catalog.Simulate(reg, names, ids)
	summary := catalog.Summarize(outcomes)
	fmt.Fprintf(w, "Members %d tried %d books each\n", members, len(ids))
	fmt.Fprintf(w, "Borrowed %d, rejected %d\n", summary.Borrowed, summary.Rejected)
	fmt.Fprintf(w, "Available after simulation %d\n", reg.Available())

	for _, o := range outcomes {
		if o.Err == nil {
			if err := reg.Return(o.BookID, o.Member); err != nil {
				return fmt.Errorf("return book %d: %w", o.BookID, err)
			}
		}
	}
	fmt.Fprintf(w, "Available after returns %d\n", reg.Available())
	return nil
}
