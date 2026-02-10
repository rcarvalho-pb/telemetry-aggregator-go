package storage

import "C"

type AggregateResult struct {
	Min   float64
	Max   float64
	Avg   float64
	P95   float64
	P99   float64
	Count int
}

type Repository interface {
	Save(res AggregateResult) error
	Close() error
}
