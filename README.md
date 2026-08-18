# Worker Pool — Go Goroutines & Channels Demo

A learning project that demonstrates **goroutines**, **channels**, and **WaitGroups** in Go by building a concurrent worker pool.

3 workers process 10 jobs in parallel. Results come back out of order — proving true concurrency.

---

## Project Structure

| File | Purpose |
|---|---|
| `job.go` | Defines `Job` (input) and `Result` (output) structs |
| `worker.go` | The function each goroutine runs — reads jobs, sends results |
| `pool.go` | Launches N workers, wires up channels, closes results when done |
| `main.go` | Sends 10 jobs in, reads 10 results out |
| `go.mod` | Module definition |

---

## How to Run

```
go run .
```

Expected output (order will vary every run):
```
worker 2 processed job 3 (3² = 9)
worker 1 processed job 1 (1² = 1)
worker 3 processed job 2 (2² = 4)
...
--- Results ---
job 3 result: 9
job 1 result: 1
...
```

The scrambled order proves the workers ran in parallel, not one after another.

---

## Key Concepts

**Goroutine** — a function launched with `go` that runs in the background concurrently. Lightweight — you can run thousands of them.

**Channel** — a pipe for passing data between goroutines safely. Send with `<-`, receive with `<-`.

**Buffered channel** — `make(chan Job, n)` holds up to `n` items before blocking the sender.

**Channel direction** — `<-chan` means receive-only, `chan<-` means send-only. Go enforces this at compile time.

**`sync.WaitGroup`** — a counter that lets you wait for a group of goroutines to finish. `Add(1)` before launching, `Done()` when finished, `Wait()` to block until all done.

**`defer`** — runs a statement when the surrounding function exits. Used here to guarantee `wg.Done()` always gets called even if the worker crashes.

**`for range` on a channel** — loops until the channel is closed. Workers stop automatically when `close(jobs)` is called.

**Deadlock** — when every goroutine is stuck waiting on each other and nobody can move forward. Avoided here by sending jobs in a separate goroutine so main can read results at the same time.

---

## How It Works

```
job sender goroutine  ──▶  jobs channel  ──▶  worker 1  ──▶  results channel
                                          ──▶  worker 2  ──▶  results channel
                                          ──▶  worker 3  ──▶  results channel
                                                                     │
main (reading results)  ◀────────────────────────────────────────────┘
```

Five goroutines running at the same time, communicating only through channels.