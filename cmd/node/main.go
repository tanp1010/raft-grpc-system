package main

import (
    "log"
    "os"
    "os/signal"
    "syscall"

    "raft-grpc-system/pkg/config"
    "raft-grpc-system/pkg/raft"
    "raft-grpc-system/pkg/grpc"
)

func main() {
    log.Println("[Node] Starting RAFT node...")

    // Load node-specific config
    cfg, err := config.LoadConfig("config/config.yaml")
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    // Initialize RAFT node
    raftNode, err := raft.NewNode(cfg)
    if err != nil {
        log.Fatalf("Failed to create RAFT node: %v", err)
    }

    // Start gRPC server for RAFT communication
    grpcServer := grpc.NewServer(raftNode)
    go grpcServer.Start(cfg.NodeAddress)

    // Start RAFT main loop (elections, heartbeats, etc.)
    go raftNode.Run()

    // Handle graceful shutdown
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    <-sigChan

    log.Println("[Node] Shutting down...")
    grpcServer.Stop()
    raftNode.Stop()
}
