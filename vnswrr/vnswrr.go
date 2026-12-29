package vnswrr

import (
	"fmt"
	"strings"
	"wrr/peer"
	"wrr/swrr"
)

// VNSWRR implements virtual node smooth weighted round-robin algorithm
type VNSWRR struct {
	Peers         []*peer.Peer
	Sequence      []*peer.Peer
	Index         int
	SeqNeedUpdate bool
	swrrAlg       *swrr.SWRR
}

// New creates a new VNSWRR instance based on SWRR algorithm
func New(peers []*peer.Peer) *VNSWRR {
	// Create SWRR algorithm instance
	swrrAlg := swrr.New(peers)

	vn := &VNSWRR{
		Peers:         peers,
		Sequence:      make([]*peer.Peer, 0),
		Index:         0,
		SeqNeedUpdate: true,
		swrrAlg:       swrrAlg,
	}

	// Initialize effective_weight to weight
	for _, peer := range peers {
		peer.EffectiveWeight = peer.Weight
	}

	// Build initial sequence
	vn.buildSequence()

	return vn
}

// buildSequence builds scheduling sequence using SWRR algorithm
func (vn *VNSWRR) buildSequence() {
	// Clear current sequence
	vn.Sequence = make([]*peer.Peer, 0)

	// Use SWRR algorithm to generate a round of scheduling sequence
	totalWeight := 0
	for _, peer := range vn.Peers {
		totalWeight += peer.EffectiveWeight
	}

	// Build sequence by calling SWRR's Select method totalWeight times
	for range totalWeight {
		selectedPeer := vn.swrrAlg.Select()
		if selectedPeer != nil {
			vn.Sequence = append(vn.Sequence, selectedPeer)
		}
	}

	vn.Index = 0
	vn.SeqNeedUpdate = false
}

// Select selects the next Peer
func (vn *VNSWRR) Select() *peer.Peer {
	// If sequence needs to be updated, rebuild it
	if vn.SeqNeedUpdate {
		vn.buildSequence()
	}

	if len(vn.Sequence) == 0 {
		return nil
	}

	selectedPeer := vn.Sequence[vn.Index]
	vn.Index = (vn.Index + 1) % len(vn.Sequence)

	return selectedPeer
}

// RunSchedule runs scheduling for specified rounds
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

// String returns a string representation of the current state
func (vn *VNSWRR) String() string {
	var builder strings.Builder
	for _, peer := range vn.Peers {
		builder.WriteString(fmt.Sprintf("%s[w:%d,ew:%d] ", peer.Name, peer.Weight, peer.EffectiveWeight))
	}
	return builder.String()
}