package unit

import (
    "reflect"
    "testing"

    "raft-grpc-system/pkg/raft"
)

func TestFSMApplyAndGet(t *testing.T) {
    fsm := raft.NewFSM()

    command := map[string]string{
        "x": "42",
        "y": "99",
    }

    fsm.Apply(command)

    val, ok := fsm.Get("x")
    if !ok || val != "42" {
        t.Errorf("Expected key 'x' to return '42', got '%s'", val)
    }

    val, ok = fsm.Get("y")
    if !ok || val != "99" {
        t.Errorf("Expected key 'y' to return '99', got '%s'", val)
    }

    val, ok = fsm.Get("z")
    if ok {
        t.Errorf("Expected key 'z' to not exist, got '%s'", val)
    }
}

func TestFSMSnapshot(t *testing.T) {
    fsm := raft.NewFSM()
    fsm.Apply(map[string]string{"a": "apple", "b": "banana"})

    snap := fsm.Snapshot()
    expected := map[string]string{"a": "apple", "b": "banana"}

    if !reflect.DeepEqual(snap, expected) {
        t.Errorf("Snapshot mismatch. Got %v, expected %v", snap, expected)
    }
}
