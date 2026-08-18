package main

// Job represents one unit of work to be processed by a worker.
type Job struct {
	ID    int 
	Input int 
}

type Result struct {
	JobID  int 
	Output int
}