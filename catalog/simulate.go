package catalog

import "sync"

type Outcome struct {
	Member string
	BookID int
	Err    error
}

type Summary struct {
	Borrowed  int
	Rejected  int
	PerMember map[string]int
}

func Simulate(reg *Registry, members []string, ids []int) []Outcome {
	attempts := make(chan Outcome)

	var wg sync.WaitGroup
	for k, member := range members {
		wg.Go(func() {
			for i := range ids {
				id := ids[(k+i)%len(ids)]
				err := reg.Borrow(id, member)
				attempts <- Outcome{Member: member, BookID: id, Err: err}
			}
		})
	}
	go func() {
		wg.Wait()
		close(attempts)
	}()

	var outcomes []Outcome
	for o := range attempts {
		outcomes = append(outcomes, o)
	}
	return outcomes
}

func Summarize(outcomes []Outcome) Summary {
	s := Summary{PerMember: make(map[string]int)}
	for _, o := range outcomes {
		if o.Err != nil {
			s.Rejected++
		} else {
			s.Borrowed++
			s.PerMember[o.Member]++
		}
	}
	return s
}
