package raft

import (
    "log"
    "sync"
)

// updateTerm sets the current term and clears votedFor if necessary
func (rn *RaftNode) updateTerm(newTerm int) {
    rn.mu.Lock()
    defer rn.mu.Unlock()

    if newTerm > rn.currentTerm {
        log.Printf("[Node %s] Updating term from %d to %d", rn.id, rn.currentTerm, newTerm)
        rn.currentTerm = newTerm
        rn.votedFor = ""
        rn.state = Follower
    }
}

// getState returns the current term and node ID
func (rn *RaftNode) getState() (int, string) {
    rn.mu.Lock()
    defer rn.mu.Unlock()
    return rn.currentTerm, rn.id
}

// voteFor sets the node this instance voted for
func (rn *RaftNode) voteFor(candidateID string) {
    rn.mu.Lock()
    defer rn.mu.Unlock()
    rn.votedFor = candidateID
    log.Printf("[Node %s] Voted for %s", rn.id, candidateID)
}

// getVotedFor returns the candidate this node voted for in current term
func (rn *RaftNode) getVotedFor() string {
    rn.mu.Lock()
    defer rn.mu.Unlock()
    return rn.votedFor
}

// getRole returns current node state (Follower, Candidate, Leader)
func (rn *RaftNode) getRole() NodeState {
    rn.mu.Lock()
    defer rn.mu.Unlock()
    return rn.state
}
