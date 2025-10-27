package observability

import (
    "log"
    "net/http"

    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
    ConsensusLatency = prometheus.NewHistogram(prometheus.HistogramOpts{
        Name:    "raft_consensus_latency_ms",
        Help:    "Time taken to reach consensus (ms)",
        Buckets: prometheus.LinearBuckets(10, 20, 10),
    })

    Uptime = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "raft_node_uptime_seconds_total",
        Help: "Total uptime of the RAFT node in seconds",
    })

    LogEntriesApplied = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "raft_log_entries_applied_total",
        Help: "Total number of log entries applied to the FSM",
    })
)

func InitMetricsServer(port string) {
    prometheus.MustRegister(ConsensusLatency, Uptime, LogEntriesApplied)

    http.Handle("/metrics", promhttp.Handler())
    log.Printf("[Metrics] Prometheus metrics server listening on :%s/metrics", port)

    go func() {
        if err := http.ListenAndServe(":"+port, nil); err != nil {
            log.Fatalf("[Metrics] Failed to start metrics server: %v", err)
        }
    }()
}
