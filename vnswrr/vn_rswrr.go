package vnswrr

import (
	"fmt"
	"strings"
	"wrr/peer"
	"wrr/rswrr"
)

// VNRSWRR 实现基于乱序RSWRR的虚拟节点平滑加权轮询算法
type VNRSWRR struct {
	Peers             []*peer.Peer
	Sequence          []*peer.Peer
	StableSequence    []*peer.Peer // 稳定阶段的序列
	Index             int
	SeqNeedUpdate     bool
	rswrrAlg          *rswrr.RSWRR
	initializingPhase bool // 是否处于初始化阶段
}

// NewVNRSWRR 创建一个新的VNRSWRR实例，基于乱序RSWRR算法
func NewVNRSWRR(peers []*peer.Peer) *VNRSWRR {
	// 使用乱序算法创建RSWRR实例
	rswrrAlg := rswrr.New(peers, rswrr.RandomSequenceAlgorithm)

	vn := &VNRSWRR{
		Peers:             peers,
		Sequence:          nil,
		StableSequence:    nil,
		Index:             0,
		SeqNeedUpdate:     true,
		rswrrAlg:          rswrrAlg,
		initializingPhase: true,
	}

	// 构建初始序列
	vn.buildSequence()

	return vn
}

// buildSequence 使用RSWRR算法构建调度序列
func (vn *VNRSWRR) buildSequence() {
	totalWeight, maxWeight, minWeight := calculateWeight(vn.Peers)

	// 清空现有序列
	vn.Sequence = make([]*peer.Peer, 0, maxWeight-minWeight)
	vn.StableSequence = make([]*peer.Peer, 0, totalWeight)

	// 权重未稳定阶段：构建增长阶段的序列
	// 通过调用RSWRR的Select方法totalWeight次来构建序列
	for i := 0; i < maxWeight-minWeight; i++ {
		selectedPeer := vn.rswrrAlg.SelectRandomSequence()
		if selectedPeer != nil {
			vn.Sequence = append(vn.Sequence, selectedPeer)
		}
	}
	if maxWeight == minWeight {
		vn.initializingPhase = false
	}

	// 权重稳定阶段：只构建稳定阶段的序列
	// 通过调用RSWRR的Select方法totalWeight次来构建序列
	for range totalWeight {
		selectedPeer := vn.rswrrAlg.SelectRandomSequence()
		if selectedPeer != nil {
			vn.StableSequence = append(vn.StableSequence, selectedPeer)
		}
	}

	vn.Index = 0
	vn.SeqNeedUpdate = false
}

// Select 选择下一个Peer
func (vn *VNRSWRR) Select() *peer.Peer {
	// 如果序列需要更新，则重新构建
	if vn.SeqNeedUpdate {
		vn.buildSequence()
	}

	// 根据阶段选择合适的序列
	var sequence []*peer.Peer
	if vn.initializingPhase && len(vn.Sequence) > 0 {
		sequence = vn.Sequence
	} else {
		sequence = vn.StableSequence
	}

	if len(sequence) == 0 {
		return nil
	}

	selectedPeer := sequence[vn.Index]
	vn.Index++

	// 一轮完成
	if vn.Index >= len(sequence) {
		// 检查是否进入稳定阶段
		if vn.initializingPhase {
			vn.initializingPhase = false

			// free vn.Sequence
			vn.Sequence = nil
		}

		vn.Index = 0
	}

	return selectedPeer
}

// RunSchedule 运行指定轮次的调度
func (vn *VNRSWRR) RunSchedule(rounds int) []string {
	result := make([]string, rounds)
	for i := range rounds {
		peer := vn.Select()
		if peer != nil {
			result[i] = peer.Name
		} else {
			result[i] = "nil"
		}
	}
	return result
}

// String 返回当前状态的字符串表示
func (vn *VNRSWRR) String() string {
	var builder strings.Builder
	for _, peer := range vn.Peers {
		builder.WriteString(fmt.Sprintf("%s[w:%d,ew:%d] ", peer.Name, peer.Weight, peer.EffectiveWeight))
	}
	return builder.String()
}

// calculateWeight 计算所有服务器节点的权重和最大权重和最小权重
func calculateWeight(peers []*peer.Peer) (int, int, int) {
	total := 0
	max := 0
	min := 0
	for _, peer := range peers {
		total += peer.Weight
		if peer.Weight > max {
			max = peer.Weight
		}
		if peer.Weight < min || min == 0 {
			min = peer.Weight
		}
	}
	return total, max, min
}
