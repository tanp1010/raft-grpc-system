package raft

import (
    "log"
    "sync"
    "time"

    "raft-grpc-system/pkg/config"
    pb "raft-grpc-system/api/raftpb"
)

type NodeState string

const (
    Follower  NodeState = "Follower"
    Candidate NodeState = "Candidate"
    Leader    NodeState = "Leader"
)

type RaftNode struct {
    mu             sync.Mutex
    id             string
    state          NodeState
    currentTerm    int
    votedFor       string
    log            []LogEntry
    peers          []string
    config         *config.Config
    applyCh        chan<- ApplyMsg
    electionReset  time.Time
    shutdownCh     chan struct{}
}

type LogEntry struct {
    Term    int
    Command interface{}
}

type ApplyMsg struct {
    CommandValid bool
    Command      interface{}
    CommandIndex int
}

func NewNode(cfg *config.Config) (*RaftNode, error) {
    rn := &RaftNode{
        id:          cfg.NodeID,
        state:       Follower,
        currentTerm: 0,
        votedFor:    "",
        log:         make([]LogEntry, 0),
        peers:       cfg.PeerAddresses,
        config:      cfg,
        applyCh:     make(chan ApplyMsg, 100),
        shutdownCh:  make(chan struct{}),
    }
    log.Printf("[Node %s] Initialized RAFT node", rn.id)
    return rn, nil
}

func (rn *RaftNode) Run() {
    for {
        select {
        case <-rn.shutdownCh:
            log.Printf("[Node %s] RAFT node shutting down", rn.id)
            return
        default:
            switch rn.state {
            case Follower:
                rn.runFollower()
            case Candidate:
                rn.runCandidate()
            case Leader:
                rn.runLeader()
            }
        }
    }
}

func (rn *RaftNode) Stop() {
    close(rn.shutdownCh)
}

// Placeholder functions
func (rn *RaftNode) runFollower()  {}
func (rn *RaftNode) runCandidate() {}
func (rn *RaftNode) runLeader()    {}
