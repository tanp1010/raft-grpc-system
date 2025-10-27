package faultinjector

import (
    "fmt"
    "math/rand"
    "os/exec"
    "time"
)

// KillNode simulates a node crash by killing its container
func KillNode(containerName string) error {
    cmd := exec.Command("docker", "kill", containerName)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("failed to kill container %s: %v - %s", containerName, err, string(output))
    }
    fmt.Printf("[FaultInjector] Killed node: %s
", containerName)
    return nil
}

// PartitionNode simulates a network partition by disconnecting the container
func PartitionNode(containerName string) error {
    cmd := exec.Command("docker", "network", "disconnect", "raft_net", containerName)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("failed to partition node %s: %v - %s", containerName, err, string(output))
    }
    fmt.Printf("[FaultInjector] Partitioned node: %s
", containerName)
    return nil
}

// DelayNode simulates artificial latency on the network interface
func DelayNode(containerName string, delayMs int) error {
    cmd := exec.Command("docker", "exec", containerName, "tc", "qdisc", "add", "dev", "eth0", "root", "netem", "delay", fmt.Sprintf("%dms", delayMs))
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("failed to delay node %s: %v - %s", containerName, err, string(output))
    }
    fmt.Printf("[FaultInjector] Added %dms delay to node: %s
", delayMs, containerName)
    return nil
}

// RandomFailure picks a random fault to inject into a container
func RandomFailure(containerName string) error {
    rand.Seed(time.Now().UnixNano())
    choice := rand.Intn(3)
    switch choice {
    case 0:
        return KillNode(containerName)
    case 1:
        return PartitionNode(containerName)
    case 2:
        return DelayNode(containerName, 300)
    default:
        return nil
    }
}
