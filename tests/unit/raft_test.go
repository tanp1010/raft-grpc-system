package unit

import (
    "testing"

    "raft-grpc-system/pkg/raft"
)

func TestRaftNodeInitialization(t *testing.T) {
    cfg := &raft.ConfigMock{
        NodeID:        "node1",
        NodeAddress:   "localhost:5001",
        PeerAddresses: []string{"localhost:5002", "localhost:5003"},
    }

    node, err := raft.NewNode(cfg)
    if err != nil {
        t.Fatalf("Failed to initialize Raft node: %v", err)
    }

    if node == nil {
        t.Fatal("Expected non-nil node instance")
    }

    if node.GetRole() != raft.Follower {
        t.Errorf("Expected state to be Follower, got %s", node.GetRole())
    }
}

// Mock config to avoid importing real config package in test
type ConfigMock struct {
    NodeID        string
    NodeAddress   string
    PeerAddresses []string
}

func (c *ConfigMock) GetPeerAddresses() []string {
    return c.PeerAddresses
}
