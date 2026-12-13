package main

import (
	"fmt"
	"time"
)

func main() {
	// 1. Durations are int64 nanoseconds with unit constants.
	d := 90 * time.Minute
	fmt.Println("duration:", d)
	fmt.Println("hours:", d.Hours(), "seconds:", d.Seconds())
	parsed, _ := time.ParseDuration("2h45m")
	fmt.Println("parsed:", parsed, "sum:", d+parsed)
	fmt.Println("truncated:", (1500 * time.Millisecond).Truncate(time.Second))

	// 2. Fixed dates keep the output the same on every run.
	t := time.Date(2024, time.March, 15, 14, 30, 0, 0, time.UTC)
	fmt.Println("time:", t)
	fmt.Println(t.Format("2006-01-02 15:04:05"))
	fmt.Println(t.Format("Jan 2, 2006 at 3:04PM"))
	fmt.Println("weekday:", t.Weekday())
	fmt.Println("year/month/day:", t.Year(), t.Month(), t.Day())

	// 3. Arithmetic and comparison.
	later := t.Add(36 * time.Hour)
	fmt.Println("later (RFC3339):", later.Format(time.RFC3339))
	fmt.Println("diff:", later.Sub(t))
	fmt.Println("AddDate one month:", t.AddDate(0, 1, 0).Format("2006-01-02"))
	fmt.Println("before:", t.Before(later), "after:", t.After(later))

	// 4. Parsing returns an error for bad input.
	p, err := time.Parse("2006-01-02", "2025-12-25")
	fmt.Println("parsed:", p.Format("Jan 2 2006"), err)
	_, err = time.Parse("2006-01-02", "2025-13-01")
	fmt.Println("bad parse:", err)

	// 5. Timers fire once; Ticker fires repeatedly.
	timer := time.NewTimer(20 * time.Millisecond)
	<-timer.C
	fmt.Println("timer fired")

	pending := time.NewTimer(time.Second)
	fmt.Println("stopped before firing:", pending.Stop())

	ticker := time.NewTicker(10 * time.Millisecond)
	ticks := 0
	for ticks < 3 {
		<-ticker.C
		ticks++
	}
	ticker.Stop()
	fmt.Println("ticks:", ticks)

	done := make(chan struct{})
	time.AfterFunc(10*time.Millisecond, func() {
		fmt.Println("AfterFunc ran")
		close(done)
	})
	<-done

	start := time.Now()
	elapsed := time.Since(start)
	fmt.Println("elapsed under 1s:", elapsed < time.Second)
}
