package rswrr

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
	"wrr/peer"
)

// RSWRR RSWRR算法结构
type RSWRR struct {
	Peers  []*peer.Peer
	Random *rand.Rand
}

// SelectAlgorithm 选择算法类型
type SelectAlgorithm int

const (
	// RandomThresholdAlgorithm 基于随机阈值的算法
	RandomThresholdAlgorithm SelectAlgorithm = iota
	// RandomSequenceAlgorithm 基于随机顺序的算法
	RandomSequenceAlgorithm
)

var THRESHOLD = 0.5

// New 创建一个新的RSWRR实例
func New(peers []*peer.Peer, algorithm SelectAlgorithm) *RSWRR {
	minWeight := calMinWeight(peers)

	// 初始化effective_weight为min_weight
	for _, peer := range peers {
		peer.EffectiveWeight = minWeight
	}

	// 使用当前时间作为随机种子
	source := rand.NewSource(time.Now().UnixNano())
	random := rand.New(source)

	rswrr := &RSWRR{
		Peers:  peers,
		Random: random,
	}

	// 如果是随机顺序算法，在初始化时打乱一次顺序
	if algorithm == RandomSequenceAlgorithm {
		rswrr.shufflePeers()
	}

	return rswrr
}

// SelectRandomThreshold 基于随机阈值的选择算法
func (r *RSWRR) SelectRandomThreshold() *peer.Peer {
	var best *peer.Peer
	total := 0

	for _, peer := range r.Peers {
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

		// 在权重相等时引入随机性
		if best == nil || peer.CurrentWeight > best.CurrentWeight ||
			(peer.CurrentWeight == best.CurrentWeight && r.Random.Float64() > THRESHOLD) {
			best = peer
		}
	}

	if best != nil {
		best.CurrentWeight -= total
	}

	return best
}

// Fisher-Yates shuffle algorithm
func (r *RSWRR) shufflePeers() {
	for i := len(r.Peers) - 1; i > 0; i-- {
		j := r.Random.Intn(i + 1)
		r.Peers[i], r.Peers[j] = r.Peers[j], r.Peers[i]
	}
}

// SelectRandomSequence 基于随机顺序的选择算法
func (r *RSWRR) SelectRandomSequence() *peer.Peer {
	// 注意：这里不再每次选择前打乱顺序，而是在初始化时打乱一次

	var best *peer.Peer
	total := 0

	for _, peer := range r.Peers {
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
func (r *RSWRR) RunSchedule(rounds int, algorithm SelectAlgorithm) []string {
	result := make([]string, rounds)
	for i := range rounds {
		var peer *peer.Peer
		switch algorithm {
		case RandomThresholdAlgorithm:
			peer = r.SelectRandomThreshold()
		case RandomSequenceAlgorithm:
			peer = r.SelectRandomSequence()
		default:
			peer = r.SelectRandomThreshold()
		}
		if peer != nil {
			result[i] = peer.Name
		} else {
			result[i] = "nil"
		}
	}
	return result
}

// String 返回当前状态的字符串表示
func (r *RSWRR) String() string {
	var builder strings.Builder
	for _, peer := range r.Peers {
		builder.WriteString(
			fmt.Sprintf("%s[w:%d,ew:%d,cw:%d] ", peer.Name, peer.Weight, peer.EffectiveWeight, peer.CurrentWeight))
	}
	return builder.String()
}

func calMinWeight(peers []*peer.Peer) int {
	minWeight := 0
	for _, peer := range peers {
		if peer.Weight < minWeight || minWeight == 0 {
			minWeight = peer.Weight
		}
	}
	return minWeight
}
