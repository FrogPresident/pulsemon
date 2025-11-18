package main

import (
	"context"
	"encoding/json"
	"fmt"
	"pulsemon/internal/probe"
	"time"
)

func main() {
	p := &probe.HTTPProbe{}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := p.Run(ctx, probe.Target{
		URL:     "https://www.google.com",
		Timeout: 3 * time.Second,
		Match:   "",
	})
	if err != nil {
		// log something
	}

	b, _ := json.Marshal(res)
	fmt.Println(string(b))
}
