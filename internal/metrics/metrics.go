package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	RequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ratelimiter_requests_total",
			Help: "Total number of rate limit check requests",
		},
		[]string{"algorithm", "namespace"},
	)

	RequestsAllowed = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ratelimiter_requests_allowed_total",
			Help: "Total number of allowed requests",
		},
		[]string{"algorithm", "namespace"},
	)

	RequestsRejected = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ratelimiter_requests_rejected_total",
			Help: "Total number of rejected requests",
		},
		[]string{"algorithm", "namespace"},
	)

	RequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "ratelimiter_request_duration_seconds",
			Help:    "Duration of rate limit check requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"algorithm", "namespace"},
	)

	RedisOperations = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ratelimiter_redis_operations_total",
			Help: "Total number of Redis operations",
		},
		[]string{"operation", "status"},
	)
)

func RecordRequest(algorithm, namespace string) {
	RequestsTotal.WithLabelValues(algorithm, namespace).Inc()
}

func RecordAllowed(algorithm, namespace string) {
	RequestsAllowed.WithLabelValues(algorithm, namespace).Inc()
}

func RecordRejected(algorithm, namespace string) {
	RequestsRejected.WithLabelValues(algorithm, namespace).Inc()
}

func RecordDuration(algorithm, namespace string, duration float64) {
	RequestDuration.WithLabelValues(algorithm, namespace).Observe(duration)
}

func RecordRedisOp(operation, status string) {
	RedisOperations.WithLabelValues(operation, status).Inc()
}
