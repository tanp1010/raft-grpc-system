package raft

import (
    "log"
    "math/rand"
    "sync"
    "time"
)

// runFollower waits for heartbeat or election timeout
func (rn *RaftNode) runFollower() {
    rn.mu.Lock()
    rn.state = Follower
    rn.mu.Unlock()

    log.Printf("[Node %s] State: Follower", rn.id)

    timeout := time.Duration(150+rand.Intn(150)) * time.Millisecond

    timer := time.NewTimer(timeout)
    defer timer.Stop()

    for {
        select {
        case <-timer.C:
            rn.mu.Lock()
            rn.state = Candidate
            rn.mu.Unlock()
            return
        case <-rn.shutdownCh:
            return
        }
    }
}

// runCandidate starts an election
func (rn *RaftNode) runCandidate() {
    rn.mu.Lock()
    rn.state = Candidate
    rn.currentTerm++
    rn.votedFor = rn.id
    term := rn.currentTerm
    rn.mu.Unlock()

    log.Printf("[Node %s] State: Candidate (Term %d)", rn.id, term)

    // TODO: Send RequestVote RPCs in real implementation
    // Simulate election success
    time.Sleep(300 * time.Millisecond)

    rn.mu.Lock()
    rn.state = Leader
    rn.mu.Unlock()
}

// runLeader sends periodic heartbeats to followers
func (rn *RaftNode) runLeader() {
    rn.mu.Lock()
    rn.state = Leader
    rn.mu.Unlock()

    log.Printf("[Node %s] State: Leader", rn.id)

    ticker := time.NewTicker(100 * time.Millisecond)
    defer ticker.Stop()

    for {
        select {
        case <-ticker.C:
            // TODO: Send AppendEntries RPC to followers
            log.Printf("[Node %s] Sending heartbeats...", rn.id)
        case <-rn.shutdownCh:
            return
        }
    }
}
