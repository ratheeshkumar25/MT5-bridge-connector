package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	OrdersReceived = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "bridge_orders_received_total",
		Help: "Total number of incoming order requests",
	})

	OrdersSent = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "bridge_orders_sent_total",
		Help: "Total number of orders successfully sent to MT5",
	})

	OrdersFailed = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "bridge_orders_failed_total",
		Help: "Orders that failed to send or process",
	})
)

func Init() {
	prometheus.MustRegister(OrdersReceived)
	prometheus.MustRegister(OrdersSent)
	prometheus.MustRegister(OrdersFailed)
}
