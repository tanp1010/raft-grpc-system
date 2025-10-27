package integration

import (
    "context"
    "testing"
    "time"

    pb "raft-grpc-system/api/raftpb"
    "google.golang.org/grpc"
)

func TestClusterHeartbeatExchange(t *testing.T) {
    nodes := []string{
        "localhost:5001",
        "localhost:5002",
        "localhost:5003",
    }

    for _, addr := range nodes {
        conn, err := grpc.Dial(addr, grpc.WithInsecure())
        if err != nil {
            t.Fatalf("Failed to connect to node %s: %v", addr, err)
        }
        defer conn.Close()

        client := pb.NewRaftServiceClient(conn)

        ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
        defer cancel()

        _, err = client.AppendEntries(ctx, &pb.AppendEntriesRequest{
            LeaderId: "test-leader",
            Term:     1,
        })
        if err != nil {
            t.Errorf("AppendEntries to %s failed: %v", addr, err)
        }
    }
}
