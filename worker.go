package main

import "fmt"

// worker is the function each goroutine runs.
func worker(id int, jobs <-chan Job, results chan<- Result) {
	for job := range jobs {
		output := job.Input * job.Input
		fmt.Printf("worker %d processed job %d (%d² = %d)\n", id, job.ID, job.Input, output)
		results <- Result{JobID: job.ID, Output: output}
	}
}