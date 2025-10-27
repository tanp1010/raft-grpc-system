package config

import (
    "gopkg.in/yaml.v2"
    "io/ioutil"
    "log"
)

// Config represents the config structure loaded from YAML
type Config struct {
    NodeID        string   `yaml:"node_id"`
    NodeAddress   string   `yaml:"node_address"`
    PeerAddresses []string `yaml:"peer_addresses"`
}

// LoadConfig reads and parses the YAML config file
func LoadConfig(path string) (*Config, error) {
    data, err := ioutil.ReadFile(path)
    if err != nil {
        return nil, err
    }

    var cfg Config
    err = yaml.Unmarshal(data, &cfg)
    if err != nil {
        return nil, err
    }

    log.Printf("[Config] Loaded config for node %s", cfg.NodeID)
    return &cfg, nil
}

// For interface compatibility in gRPC coordinator
func (c *Config) GetPeerAddresses() []string {
    return c.PeerAddresses
}
