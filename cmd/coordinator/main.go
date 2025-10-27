package main

import (
    "log"
    "os"
    "time"

    "raft-grpc-system/pkg/config"
    "raft-grpc-system/pkg/grpc"
)

func main() {
    log.Println("[Coordinator] Starting RAFT coordinator...")

    // Load cluster configuration
    cfg, err := config.LoadConfig("config/config.yaml")
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    // Initialize coordinator gRPC client
    coordinator := grpc.NewCoordinator(cfg)

    // Bootstrap cluster
    err = coordinator.BootstrapCluster()
    if err != nil {
        log.Fatalf("Failed to bootstrap cluster: %v", err)
    }

    log.Println("[Coordinator] Cluster bootstrapped successfully. Monitoring...")

    // Monitor and orchestrate
    for {
        err := coordinator.MonitorHealth()
        if err != nil {
            log.Printf("Health check error: %v", err)
        }
        time.Sleep(5 * time.Second)
    }
}
