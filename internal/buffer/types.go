package buffer

import "C"

type MetricEvent struct {
	Value     float64
	Timestamp int64
}

type Batch struct {
	Events []MetricEvent
}
