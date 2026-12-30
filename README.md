# loandesk

Advanced Programming 1, assignment 2, concurrency part. Requires Go 1.26 or newer.

## How to run

Exercises, `a1` to `a6`:

```
go run -race ./exercises/a1
```

Command, from the repository root:

```
go run ./cmd/loandesk
go run ./cmd/loandesk -file books.csv -workers 8 -members 5
```

Tests and checks:

```
go test -race -count=10 ./...
gofmt -l .
go vet ./...
```

## Output of `go run ./cmd/loandesk`

```
Loaded 12 books from books.csv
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
```

## Exercise questions

### A1. Six goroutines write to the same slice `fees`. Why is there no data race and no need for a mutex?

TODO

### A2. Why is the order of the six IDs guaranteed here, while the order of results in a worker pool with two workers is not?

TODO

### A3. Move the third send above the receive and run the program. What happens, and why?

TODO (with the first line of the message)

### A4. A classmate stops the loop when `id == 0`. Which IDs does that version print, and why is it wrong for this catalog?

TODO

### A5. After `close(done)`, why can the producer still send one more number, and why does `main` drain the channel before it prints `producer stopped`?

TODO

### A6. Without `-race` the unsafe program may print 20000. Why is it still wrong? Describe one order of reads and writes that loses an update.

Five runs of the given unsafe program without `-race`:

```
count: 20000
count: 20000
count: 20000
count: 15067
count: 20000
```

First three lines of the race report:

```
==================
WARNING: DATA RACE
Read at 0x00c00010e078 by goroutine 9:
```

TODO

## Design questions

### 1. Who closes `jobs`, `results` and the outcomes channel? Why can a worker not close `results`?

TODO

### 2. What would happen if only the producer checked `done` and the workers sent with a plain `results <- r`?

TODO

### 3. Why does the command never print the count of the cancelled run?

TODO

### 4. What exactly does the mutex in `Registry` protect? Why must the check and the update happen under one lock?

TODO

### 5. Change the record for ID 7 from 30 loan days to 0. Predict the new counts and the simulation lines, then run with 1 and with 8 workers. Which lines change? What changes inside the program even though the output does not?

TODO
