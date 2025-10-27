package fuzz

import (
    "testing"

    "raft-grpc-system/pkg/raft"
)

func FuzzFSMApply(f *testing.F) {
    f.Add("key1", "value1")
    f.Add("key2", "value2")

    f.Fuzz(func(t *testing.T, k, v string) {
        fsm := raft.NewFSM()
        cmd := map[string]string{k: v}
        fsm.Apply(cmd)

        result, ok := fsm.Get(k)
        if !ok {
            t.Errorf("Expected key %s to exist after Apply", k)
        }
        if result != v {
            t.Errorf("Expected value %s for key %s, got %s", v, k, result)
        }
    })
}
