package main

import (
	"context"
	"encoding/json"
	"fmt"
	"pulsemon/internal/probe"
	"pulsemon/internal/scheduler"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := make(chan probe.Result)

	job := &scheduler.Job{
		Name:  "homepage-http",
		Probe: &probe.HTTPProbe{},
		Target: probe.Target{
			URL:     "https://google.com",
			Timeout: 3 * time.Second,
			Match:   "G",
		},
		Interval: 5 * time.Second, // 5 seconds for every time
		Timeout:  3 * time.Second,
		FailN:    3, // Continue failure over 3 times
	}

	go job.Run(ctx, out)

	for res := range out {
		b, _ := json.Marshal(res)
		fmt.Println(string(b))
	}
}
