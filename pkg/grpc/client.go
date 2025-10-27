package grpc

import (
    "context"
    "log"
    "time"

    "google.golang.org/grpc"
    pb "raft-grpc-system/api/raftpb"
)

type RaftClient struct {
    clients map[string]pb.RaftServiceClient
}

func NewCoordinator(cfg interface{}) *RaftClient {
    rc := &RaftClient{
        clients: make(map[string]pb.RaftServiceClient),
    }

    // Cast to map-compatible struct (assumes cfg has PeerAddresses field)
    conf := cfg.(interface{ GetPeerAddresses() []string })

    for _, addr := range conf.GetPeerAddresses() {
        conn, err := grpc.Dial(addr, grpc.WithInsecure())
        if err != nil {
            log.Printf("[gRPC-Client] Failed to connect to %s: %v", addr, err)
            continue
        }
        rc.clients[addr] = pb.NewRaftServiceClient(conn)
        log.Printf("[gRPC-Client] Connected to %s", addr)
    }
    return rc
}

// BootstrapCluster simulates coordination logic to trigger cluster start
func (rc *RaftClient) BootstrapCluster() error {
    log.Println("[Coordinator] Bootstrapping cluster...")

    // Placeholder: send dummy heartbeat to each node
    for addr, client := range rc.clients {
        ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
        defer cancel()
        _, err := client.AppendEntries(ctx, &pb.AppendEntriesRequest{
            LeaderId: "coordinator",
            Term:     1,
        })
        if err != nil {
            log.Printf("[Coordinator] Failed to contact %s: %v", addr, err)
        }
    }

    return nil
}

// MonitorHealth simulates periodic pings
func (rc *RaftClient) MonitorHealth() error {
    log.Println("[Coordinator] Monitoring node health...")

    for addr, client := range rc.clients {
        ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
        defer cancel()
        _, err := client.RequestVote(ctx, &pb.RequestVoteRequest{
            CandidateId: "coordinator",
            Term:        1,
        })
        if err != nil {
            log.Printf("[Coordinator] Health check failed for %s: %v", addr, err)
        } else {
            log.Printf("[Coordinator] %s is alive", addr)
        }
    }

    return nil
}
