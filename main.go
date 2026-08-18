package main

import "fmt"

func main() {
	const numWorkers = 1
	const numJobs    = 10

	jobs, results := startPool(numWorkers)

	// send jobs in a separate goroutine so main can read results at the same time
	go func() {
		for i := 1; i <= numJobs; i++ {
			jobs <- Job{ID: i, Input: i}
		}
		close(jobs) 
	}()

	// read all results back (range stops when results channel is closed)
	fmt.Println("\n--- Results ---")
	for result := range results {
		fmt.Printf("job %d result: %d\n", result.JobID, result.Output)
	}
}