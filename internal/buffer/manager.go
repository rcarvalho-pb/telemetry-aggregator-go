package buffer

/*
#cgo LDFLAGS: -L../../lib -lengine
#include "../../lib/telemetry.h"
*/
import "C"
import (
	"fmt"
	"log/slog"
	"sync"
	"time"
	"unsafe"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/rcarvalho-pb/telemetry-aggregator-go/internal/storage"
)

var (
	metricLatencyAvg = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "telemetry_engine_latency_avg_ms",
		Help: "A média de latência processada pelo motor Zig",
	})
	metricLatencyP99 = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "telemetry_engine_latency_p99_ms",
		Help: "O P99 de latência processado pelo motor Zig",
	})
	metricBatchCount = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "telemetry_engine_events_total",
		Help: "Total de eventos processados pelo motor",
	})
)

type Manager struct {
	batchSize     int
	flushInterval time.Duration
	mu            sync.Mutex
	eventChan     chan MetricEvent
	pool          *sync.Pool
	currentBatch  *Batch
	repo          storage.Repository
}

func NewManager(size int, interval time.Duration, repo storage.Repository) *Manager {
	return &Manager{
		batchSize:     size,
		flushInterval: interval,
		eventChan:     make(chan MetricEvent, size*2),
		repo:          repo,
		pool: &sync.Pool{
			New: func() any {
				return &Batch{Events: make([]MetricEvent, 0, size)}
			},
		},
	}
}

func (m *Manager) Start() {
	m.currentBatch = m.pool.Get().(*Batch)
	ticker := time.NewTicker(m.flushInterval)

	go func() {
		for {
			select {
			case event := <-m.eventChan:
				m.currentBatch.Events = append(m.currentBatch.Events, event)
				if len(m.currentBatch.Events) >= m.batchSize {
					m.flush()
					ticker.Reset(m.flushInterval)
				}
			case <-ticker.C:
				if len(m.currentBatch.Events) > 0 {
					m.flush()
				}
			}
		}
	}()
}

func (m *Manager) Add(e MetricEvent) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.eventChan <- e
}

func (m *Manager) flush() {
	oldBatch := m.currentBatch

	m.currentBatch = m.pool.Get().(*Batch)
	m.currentBatch.Events = m.currentBatch.Events[:0]

	go m.process(oldBatch)
}

func (m *Manager) process(b *Batch) {
	if len(b.Events) == 0 {
		return
	}

	eventsPtr := (*C.MetricEvent)(unsafe.Pointer(&b.Events[0]))
	count := C.int(len(b.Events))

	res := C.calculate_stats(eventsPtr, count)

	metricLatencyAvg.Set(float64(res.avg))
	metricLatencyP99.Set(float64(res.p99))
	metricBatchCount.Set(float64(res.count))

	fmt.Printf("Batch Processado: Count=%d, Avg=%.2f, Max=%.2f, P95=%.2f, P99=%.2f\n",
		res.count, float64(res.avg), float64(res.max), float64(res.p95), float64(res.p99),
	)

	agg := storage.AggregateResult{
		Min:   float64(res.min),
		Max:   float64(res.max),
		Avg:   float64(res.avg),
		P95:   float64(res.p95),
		P99:   float64(res.p99),
		Count: int(res.count),
	}

	go func() {
		if err := m.repo.Save(agg); err != nil {
			slog.Error("failed to save to storage", "error", err)
		}
	}()

	m.pool.Put(b)
}
