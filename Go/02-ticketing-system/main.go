package main

import (
	"flag"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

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
	numTickets int
	numWorkers int
	mode       string
}

func parseFlags() config {
	var cfg config
	flag.IntVar(&cfg.numTickets, "tickets", 100, "number of tickets available")
	flag.IntVar(&cfg.numWorkers, "workers", 8, "number of concurrent sellers")
	flag.StringVar(&cfg.mode, "mode", "safe", "sae | unsafe")
	flag.Parse()

	return cfg
}

// ---------------------------------------------------------------------------
// Safe mode: mutex-guarded counter.
//
// The critical section is the whole read-decide-write:
//
//   lock
//   if tickets > 0 { tickets--; sold++ }
//   unlock
//
// Because the lock covers the *decision* (tickets > 0) and the *write*
// (tickets--), no two workers can both see "1 left" and both sell it.
// ---------------------------------------------------------------------------

func runSafe(cfg config) {
	var (
		mu       sync.Mutex
		tickets  = cfg.numTickets
		sold     int
		rejected int
	)
	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < cfg.numWorkers; i++ {
		wg.Add(1)
		go func(workerId int) {
			defer wg.Done()

			for {
				mu.Lock()
				if tickets <= 0 {
					mu.Unlock()
					return // sold out, worker exists
				}
				tickets--
				sold++
				mu.Unlock()

				// Simulate the work of "selling" (payment, email, etc.)
				// outside the lock so we don't hold it longer than needed.
				time.Sleep(time.Millisecond)
			}
		}(i)
	}
	// Workers that race to a sold-out state don't need to "reject" —
	// they just exit. rejected stays 0 here; kept for symmetry with unsafe.
	wg.Wait()
	elapsed := time.Since(start)

	fmt.Printf("== Results ==\n")
	fmt.Printf("sold:       %d\n", sold)
	fmt.Printf("remaining:  %d\n", tickets)
	fmt.Printf("rejected:   %d\n", rejected)
	fmt.Printf("elapsed:    %v\n", elapsed)
	fmt.Printf("invariant:  sold + remaining == %d ? ", cfg.numTickets)

	if sold+tickets == cfg.numTickets {
		fmt.Println("OK")
	} else {
		fmt.Println("BROKEN")
	}
}

// ---------------------------------------------------------------------------
// Unsafe mode: no lock. This is the bug.
//
// Two workers can both read `tickets == 1`, both pass the `> 0` check,
// both decrement, and both increment `sold`. Result: sold = 101, tickets = -1.
//
// The window is tiny (between the read and the write), so it doesn't always
// happen — but under load it *will*. Run with -race to see the detector
// flag it as a data race even when the numbers happen to look okay.
// ---------------------------------------------------------------------------
func runUnsafe(cfg config) {
	const trials = 10
	broken := 0
	oversold := 0

	for t := 0; t < trials; t++ {
		var (
			tickets = cfg.numTickets
			sold    int64
		)
		var wg sync.WaitGroup
		for i := 0; i < cfg.numWorkers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					if tickets <= 0 {
						return
					}
					tickets--
					atomic.AddInt64(&sold, 1)
					time.Sleep(100 * time.Microsecond)
				}
			}()
		}
		wg.Wait()
		if int(sold) != cfg.numTickets {
			broken++
			if int(sold) > cfg.numTickets {
				oversold++
			}
		}
	}

	fmt.Printf("trials:     %d\n", trials)
	fmt.Printf("broken:     %d / %d\n", broken, trials)
	fmt.Printf("oversold:   %d / %d\n", oversold, trials)
	if broken > 0 {
		fmt.Println("RESULT:     race demonstrated — invariant broken in some runs")
	} else {
		fmt.Println("RESULT:     lucky run — invariant held this time (try more trials)")
	}
}

func main() {
	cfg := parseFlags()

	fmt.Printf("== Ticketing System ==\n")
	fmt.Printf("mode:      %s\n", cfg.mode)
	fmt.Printf("tickets:   %d\n", cfg.numTickets)
	fmt.Printf("workers:   %d\n", cfg.numWorkers)
	fmt.Println()

	switch cfg.mode {
	case "unsafe":
		runUnsafe(cfg)
	case "safe":
		runSafe(cfg)
	default:
		fmt.Printf("unknown mode %q  (use safe|unsafe)\n", cfg.mode)
	}
}
