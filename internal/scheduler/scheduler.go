package scheduler

import (
	"context"
	"pulsemon/internal/probe"
	"time"
)

type Job struct {
	Name     string
	Probe    probe.Probe
	Target   probe.Target
	Interval time.Duration
	Timeout  time.Duration
	FailN    int
}

func (j *Job) Run(ctx context.Context, out chan<- probe.Result) {
	// At least try it one time
	if j.FailN <= 0 {
		j.FailN = 1
	}
	ticker := time.NewTicker(j.Interval)
	defer ticker.Stop()

	// Init failStreak ,if failing increase value.
	failStreak := 0

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			checkCtx, cancel := context.WithTimeout(ctx, j.Timeout)
			res, err := j.Probe.Run(checkCtx, j.Target)
			cancel()

			if err != nil && res.Error == "" {
				res.Error = err.Error()
			}

			if res.OK {
				failStreak = 0
			} else {
				failStreak++
			}

			if failStreak >= j.FailN {
				res.Down = true
			} else {
				res.Down = false
			}

			out <- res
		}
	}
}
