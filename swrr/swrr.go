package swrr

import (
	"fmt"
	"strings"
	"wrr/peer"
)

// SWRR 实现Nginx的平滑加权轮询算法
type SWRR struct {
	Peers []*peer.Peer
}

// New 创建一个新的SWRR实例
func New(peers []*peer.Peer) *SWRR {
	// 初始化effective_weight为weight
	for _, peer := range peers {
		peer.EffectiveWeight = peer.Weight
	}
	return &SWRR{
		Peers: peers,
	}
}

// Select 选择下一个Peer
func (s *SWRR) Select() *peer.Peer {
	var best *peer.Peer
	total := 0

	for _, peer := range s.Peers {
		if peer.Down {
			continue
		}

		// 检查max_fails和fail_timeout
		if peer.MaxFails > 0 && peer.Fails >= peer.MaxFails && 0-peer.Checked <= peer.FailTimeout {
			continue
		}

		// 检查max_conns
		if peer.MaxConns > 0 && peer.Conns >= peer.MaxConns {
			continue
		}

		peer.CurrentWeight += peer.EffectiveWeight
		total += peer.EffectiveWeight

		if peer.EffectiveWeight < peer.Weight {
			peer.EffectiveWeight++
		}

		if best == nil || peer.CurrentWeight > best.CurrentWeight {
			best = peer
		}
	}

	if best != nil {
		best.CurrentWeight -= total
	}

	return best
}

// RunSchedule 运行指定轮次的调度
func (s *SWRR) RunSchedule(rounds int) []string {
	result := make([]string, rounds)
	for i := range rounds {
		peer := s.Select()
		if peer != nil {
			result[i] = peer.Name
		} else {
			result[i] = "nil"
		}
	}
	return result
}

// String 返回当前状态的字符串表示
func (s *SWRR) String() string {
	var builder strings.Builder
	for _, peer := range s.Peers {
		builder.WriteString(
			fmt.Sprintf("%s[w:%d,ew:%d,cw:%d] ", peer.Name, peer.Weight, peer.EffectiveWeight, peer.CurrentWeight))
	}
	return builder.String()
}
