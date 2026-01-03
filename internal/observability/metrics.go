package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	PaymentsCreated = promauto.NewCounter(prometheus.CounterOpts{
		Name: "payments_created_total",
		Help: "The total number of created payments",
	})

	PaymentsProcessed = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "payments_processed_total",
		Help: "The total number of processed payments",
	}, []string{"status"})

	QueuePublishErrors = promauto.NewCounter(prometheus.CounterOpts{
		Name: "queue_publish_errors",
		Help: "The total number of errors when publishing to the queue",
	})
)
