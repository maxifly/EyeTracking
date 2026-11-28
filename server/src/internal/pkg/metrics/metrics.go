package metrics

import "sync/atomic"

type Metrics struct {
	requests atomic.Uint64
	errors   atomic.Uint64
}

type Snapshot struct {
	Requests uint64 `json:"requests"`
	Errors   uint64 `json:"errors"`
}

func New() *Metrics {
	return &Metrics{}
}

func (metrics *Metrics) Request() {
	metrics.requests.Add(1)
}

func (metrics *Metrics) Error() {
	metrics.errors.Add(1)
}

func (metrics *Metrics) Snapshot() Snapshot {
	return Snapshot{
		Requests: metrics.requests.Load(),
		Errors:   metrics.errors.Load(),
	}
}
