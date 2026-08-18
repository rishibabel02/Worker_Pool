package main

import "sync"

func startPool(n int) (chan<- Job, <-chan Result) {
	jobs    := make(chan Job, n)    
	results := make(chan Result, n) 

	var wg sync.WaitGroup

	for i := 1; i <= n; i++ {
		wg.Add(1) // tell WaitGroup: one more goroutine is starting
		go func(id int) {
			defer wg.Done() // tell WaitGroup: this goroutine is done
			worker(id, jobs, results)
		}(i)
	}

	// close results channel once ALL workers finish
	go func() {
		wg.Wait()
		close(results)
	}()

	return jobs, results
}