package vnswrr

import (
	"fmt"
	"strings"
	"wrr/peer"
	"wrr/rswrr"
)

// VNRSWRR implements virtual node smooth weighted round-robin algorithm based on shuffled RSWRR
type VNRSWRR struct {
	Peers             []*peer.Peer
	Sequence          []*peer.Peer
	StableSequence    []*peer.Peer // Sequence for stable phase
	Index             int
	SeqNeedUpdate     bool
	rswrrAlg          *rswrr.RSWRR
	initializingPhase bool // Whether in initialization phase
}

// NewVNRSWRR creates a new VNRSWRR instance based on shuffled RSWRR algorithm
func NewVNRSWRR(peers []*peer.Peer) *VNRSWRR {
	// Create RSWRR instance using shuffle algorithm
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

	// Build initial sequence
	vn.buildSequence()

	return vn
}

// buildSequence builds scheduling sequence using RSWRR algorithm
func (vn *VNRSWRR) buildSequence() {
	totalWeight, maxWeight, minWeight := calculateWeight(vn.Peers)

	// Clear current sequence
	vn.Sequence = make([]*peer.Peer, 0, maxWeight-minWeight)
	vn.StableSequence = make([]*peer.Peer, 0, totalWeight)

	// Unstable weight phase: build sequence for growth phase
	// Build sequence by calling RSWRR's Select method totalWeight times
	for i := 0; i < maxWeight-minWeight; i++ {
		selectedPeer := vn.rswrrAlg.SelectRandomSequence()
		if selectedPeer != nil {
			vn.Sequence = append(vn.Sequence, selectedPeer)
		}
	}
	if maxWeight == minWeight {
		vn.initializingPhase = false
	}

	// Stable weight phase: only build sequence for stable phase
	// Build sequence by calling RSWRR's Select method totalWeight times
	for range totalWeight {
		selectedPeer := vn.rswrrAlg.SelectRandomSequence()
		if selectedPeer != nil {
			vn.StableSequence = append(vn.StableSequence, selectedPeer)
		}
	}

	vn.Index = 0
	vn.SeqNeedUpdate = false
}

// Select selects the next Peer
func (vn *VNRSWRR) Select() *peer.Peer {
	// If sequence needs to be updated, rebuild it
	if vn.SeqNeedUpdate {
		vn.buildSequence()
	}

	// Select appropriate sequence based on phase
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

	// One round completed
	if vn.Index >= len(sequence) {
		// Check if entering stable phase
		if vn.initializingPhase {
			vn.initializingPhase = false

			// free vn.Sequence
			vn.Sequence = nil
		}

		vn.Index = 0
	}

	return selectedPeer
}

// RunSchedule runs scheduling for specified rounds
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

// String returns a string representation of the current state
func (vn *VNRSWRR) String() string {
	var builder strings.Builder
	for _, peer := range vn.Peers {
		builder.WriteString(fmt.Sprintf("%s[w:%d,ew:%d] ", peer.Name, peer.Weight, peer.EffectiveWeight))
	}
	return builder.String()
}

// calculateWeight calculates the total weight, maximum weight and minimum weight of all server nodes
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