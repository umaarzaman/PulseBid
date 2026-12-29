package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics holds Prometheus instrumentation for PulseBid.
type Metrics struct {
	AuctionsTotal       *prometheus.CounterVec
	BidsTotal           *prometheus.CounterVec
	AuctionDuration     prometheus.Histogram
	BudgetDeductedTotal prometheus.Counter
	HTTPRequestsTotal   *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec
}

// New registers and returns PulseBid Prometheus metrics.
func New() *Metrics {
	return &Metrics{
		AuctionsTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "pulsebid_auctions_total",
			Help: "Total number of auctions executed, partitioned by status.",
		}, []string{"status"}),
		BidsTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "pulsebid_bids_total",
			Help: "Total number of bids processed, partitioned by status.",
		}, []string{"status"}),
		AuctionDuration: promauto.NewHistogram(prometheus.HistogramOpts{
			Name:    "pulsebid_auction_duration_seconds",
			Help:    "Duration of auction execution in seconds.",
			Buckets: prometheus.DefBuckets,
		}),
		BudgetDeductedTotal: promauto.NewCounter(prometheus.CounterOpts{
			Name: "pulsebid_budget_deducted_micros_total",
			Help: "Total campaign budget deducted in micro-dollars.",
		}),
		HTTPRequestsTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "pulsebid_http_requests_total",
			Help: "Total HTTP requests processed.",
		}, []string{"method", "path", "status"}),
		HTTPRequestDuration: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "pulsebid_http_request_duration_seconds",
			Help:    "HTTP request latency in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"}),
	}
}
