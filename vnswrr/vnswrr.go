package vnswrr

import (
	"fmt"
	"strings"
	"wrr/peer"
	"wrr/swrr"
)

// VNSWRR 实现虚拟节点平滑加权轮询算法
type VNSWRR struct {
	Peers         []*peer.Peer
	Sequence      []*peer.Peer
	Index         int
	SeqNeedUpdate bool
	swrrAlg       *swrr.SWRR
}

// New 创建一个新的VNSWRR实例，基于SWRR算法
func New(peers []*peer.Peer) *VNSWRR {
	// 创建SWRR算法实例
	swrrAlg := swrr.New(peers)

	vn := &VNSWRR{
		Peers:         peers,
		Sequence:      make([]*peer.Peer, 0),
		Index:         0,
		SeqNeedUpdate: true,
		swrrAlg:       swrrAlg,
	}

	// 初始化effective_weight为weight
	for _, peer := range peers {
		peer.EffectiveWeight = peer.Weight
	}

	// 构建初始序列
	vn.buildSequence()

	return vn
}

// buildSequence 使用SWRR算法构建调度序列
func (vn *VNSWRR) buildSequence() {
	// 清空现有序列
	vn.Sequence = make([]*peer.Peer, 0)

	// 使用SWRR算法生成一轮调度序列
	totalWeight := 0
	for _, peer := range vn.Peers {
		totalWeight += peer.EffectiveWeight
	}

	// 通过调用SWRR的Select方法totalWeight次来构建序列
	for range totalWeight {
		selectedPeer := vn.swrrAlg.Select()
		if selectedPeer != nil {
			vn.Sequence = append(vn.Sequence, selectedPeer)
		}
	}

	vn.Index = 0
	vn.SeqNeedUpdate = false
}

// Select 选择下一个Peer
func (vn *VNSWRR) Select() *peer.Peer {
	// 如果序列需要更新，则重新构建
	if vn.SeqNeedUpdate {
		vn.buildSequence()
	}

	if len(vn.Sequence) == 0 {
		return nil
	}

	selectedPeer := vn.Sequence[vn.Index]
	vn.Index++

	return selectedPeer
}

// RunSchedule 运行指定轮次的调度
func (vn *VNSWRR) RunSchedule(rounds int) []string {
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
func (vn *VNSWRR) String() string {
	var builder strings.Builder
	for _, peer := range vn.Peers {
		builder.WriteString(fmt.Sprintf("%s[w:%d,ew:%d] ", peer.Name, peer.Weight, peer.EffectiveWeight))
	}
	return builder.String()
}
