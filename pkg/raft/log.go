package raft

import (
    "log"
    "sync"
)

// RaftLog handles log replication and storage for the RAFT node
type RaftLog struct {
    mu    sync.Mutex
    logs  []LogEntry
}

// NewRaftLog creates a new RaftLog instance
func NewRaftLog() *RaftLog {
    return &RaftLog{
        logs: make([]LogEntry, 0),
    }
}

// Append adds a new entry to the log
func (rl *RaftLog) Append(entry LogEntry) {
    rl.mu.Lock()
    defer rl.mu.Unlock()
    rl.logs = append(rl.logs, entry)
    log.Printf("[Log] Appended entry at index %d: %+v", len(rl.logs)-1, entry)
}

// Get returns the log entry at a given index
func (rl *RaftLog) Get(index int) (LogEntry, bool) {
    rl.mu.Lock()
    defer rl.mu.Unlock()
    if index < 0 || index >= len(rl.logs) {
        return LogEntry{}, false
    }
    return rl.logs[index], true
}

// LastIndex returns the last index in the log
func (rl *RaftLog) LastIndex() int {
    rl.mu.Lock()
    defer rl.mu.Unlock()
    return len(rl.logs) - 1
}

// Entries returns a slice of log entries starting at a given index
func (rl *RaftLog) Entries(start int) []LogEntry {
    rl.mu.Lock()
    defer rl.mu.Unlock()
    if start < 0 || start >= len(rl.logs) {
        return []LogEntry{}
    }
    return append([]LogEntry{}, rl.logs[start:]...)
}
