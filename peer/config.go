package peer

import (
	"encoding/json"
	"fmt"
	"os"
)

// PeerConfig 表示配置文件中单个服务器节点的配置
type PeerConfig struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
}

// Config 表示整个配置文件的结构
type Config struct {
	Peers []PeerConfig `json:"peers"`
}

// LoadPeersFromConfig 从配置文件加载服务器节点
func LoadPeersFromConfig(configFile string) ([]*Peer, error) {
	// 读取配置文件
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %v", err)
	}

	// 解析JSON配置
	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config file: %v", err)
	}

	// 创建Peer数组
	peers := make([]*Peer, len(config.Peers))
	for i, peerConfig := range config.Peers {
		peers[i] = NewPeer(peerConfig.Name, peerConfig.Weight)
	}

	return peers, nil
}