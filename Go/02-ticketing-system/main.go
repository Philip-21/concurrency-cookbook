package main

import "flag"

// Case 02: Ticketing System
//
// Problem:  N workers sell tickets from a shared pool. Without a lock,
//           two workers can read "1 ticket left" at the same time, both
//           sell it, and the counter goes negative — you oversell.
// Resource: A shared counter (tickets remaining).
// Fix:      sync.Mutex around the read-decide-write critical section,
//           or atomic operations for simple counters.
//
// Real-world use cases:
//   - Concert/flight ticket sales (overselling inventory)
//   - Inventory decrement on an e-commerce checkout
//   - Withdrawing from a shared bank account
//   - Any "check then act" on shared mutable state
//
// Run:  go run .                    (safe, locked)
//       go run . -race              (race detector catches the unsafeness)
//       go run . -mode=unsafe       (shows the oversell bug)
// Try:  compare "sold" vs "tickets available" between modes.
//
// Lesson: the race window is between reading shared state and writing it
//         back. A mutex makes that read-modify-write atomic. Without it,
//         concurrent workers see stale values and act on them.
//
// | Metric          | Safe (locked) | Unsafe (no lock) | What it means        |
// |-----------------|---------------|------------------|----------------------|
// | Tickets sold    | 100           | 100+             | oversold inventory   |
// | Remaining       | 0             | negative         | impossible state     |
// | Race detected   | no            | yes (-race)      | data race on counter |

type config struct {
	nuTickets  int
	nuwWorkers int
	mode       string
}

func parseFlags() config {
	var cfg config
	flag.IntVar(&cfg.nuTickets, "tickets", 100, "number of tickets available")

	return cfg
}

