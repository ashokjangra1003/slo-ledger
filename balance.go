package main

import (
	"fmt"
)

type Input struct {
	TargetBP int64     `json:"target_bp"`
	Batches  [][]int64 `json:"batches"`
}

// Balance tracks a service error budget through successive request batches.
func Balance(in Input) ([]int64, error) {
	var zero []int64
	if in.TargetBP < 0 || in.TargetBP > 10000 {
		return zero, fmt.Errorf("target must be 0..10000")
	}
	var total, bad int64
	out := []int64{}
	for _, v := range in.Batches {
		if len(v) != 2 || v[1] < 0 || v[0] < v[1] || v[0] > 1e12-total {
			return zero, fmt.Errorf("invalid batch")
		}
		total += v[0]
		bad += v[1]
		out = append(out, total*(10000-in.TargetBP)/10000-bad)
	}
	return out, nil
}
