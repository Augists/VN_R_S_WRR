package peer

import (
	"encoding/json"
	"fmt"
	"os"
)

// PeerConfig represents the configuration of a single server node in the configuration file
type PeerConfig struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
}

// Config represents the structure of the entire configuration file
type Config struct {
	Peers []PeerConfig `json:"peers"`
}

// LoadPeersFromConfig loads server nodes from configuration file
func LoadPeersFromConfig(configFile string) ([]*Peer, error) {
	// Read configuration file
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %v", err)
	}

	// Parse JSON configuration
	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config file: %v", err)
	}

	// Create Peer array
	peers := make([]*Peer, len(config.Peers))
	for i, peerConfig := range config.Peers {
		peers[i] = NewPeer(peerConfig.Name, peerConfig.Weight)
	}

	return peers, nil
}