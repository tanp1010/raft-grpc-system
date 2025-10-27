package raft

import (
    "log"
    "sync"
)

// FSM represents the finite state machine that applies committed commands
type FSM struct {
    mu     sync.Mutex
    state  map[string]string // Simple in-memory key-value store
}

// NewFSM creates a new FSM instance
func NewFSM() *FSM {
    return &FSM{
        state: make(map[string]string),
    }
}

// Apply applies a command to the FSM
func (fsm *FSM) Apply(command interface{}) {
    fsm.mu.Lock()
    defer fsm.mu.Unlock()

    // Example: command is expected to be a map[string]string
    cmdMap, ok := command.(map[string]string)
    if !ok {
        log.Printf("[FSM] Invalid command type: %T", command)
        return
    }

    for k, v := range cmdMap {
        fsm.state[k] = v
        log.Printf("[FSM] Applied: %s = %s", k, v)
    }
}

// Get returns the current value of a key
func (fsm *FSM) Get(key string) (string, bool) {
    fsm.mu.Lock()
    defer fsm.mu.Unlock()
    val, exists := fsm.state[key]
    return val, exists
}

// Snapshot returns a copy of the current state
func (fsm *FSM) Snapshot() map[string]string {
    fsm.mu.Lock()
    defer fsm.mu.Unlock()
    snapshot := make(map[string]string)
    for k, v := range fsm.state {
        snapshot[k] = v
    }
    return snapshot
}
