package faultinjector

import (
    "fmt"
    "os/exec"
)

// RestoreNode reconnects a container to the RAFT Docker network
func RestoreNode(containerName string) error {
    cmd := exec.Command("docker", "network", "connect", "raft_net", containerName)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("failed to restore node %s: %v - %s", containerName, err, string(output))
    }
    fmt.Printf("[FaultInjector] Restored network connectivity for node: %s\n", containerName)
    return nil
}

// ClearDelay removes all artificial network delay from a container
func ClearDelay(containerName string) error {
    cmd := exec.Command("docker", "exec", containerName, "tc", "qdisc", "del", "dev", "eth0", "root", "netem")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("failed to clear delay on node %s: %v - %s", containerName, err, string(output))
    }
    fmt.Printf("[FaultInjector] Cleared network delay for node: %s\n", containerName)
    return nil
}
