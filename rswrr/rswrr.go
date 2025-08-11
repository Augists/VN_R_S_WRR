package rswrr

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
	"wrr/peer"
)

// RSWRR RSWRR algorithm structure
type RSWRR struct {
	Peers  []*peer.Peer
	Random *rand.Rand
}

// SelectAlgorithm selection algorithm type
type SelectAlgorithm int

const (
	// RandomThresholdAlgorithm algorithm based on random threshold
	RandomThresholdAlgorithm SelectAlgorithm = iota
	// RandomSequenceAlgorithm algorithm based on random sequence
	RandomSequenceAlgorithm
)

var THRESHOLD = 0.5

// New creates a new RSWRR instance
func New(peers []*peer.Peer, algorithm SelectAlgorithm) *RSWRR {
	minWeight := calMinWeight(peers)

	// Initialize effective_weight to min_weight
	for _, peer := range peers {
		peer.EffectiveWeight = minWeight
	}

	// Use current time as random seed
	source := rand.NewSource(time.Now().UnixNano())
	random := rand.New(source)

	rswrr := &RSWRR{
		Peers:  peers,
		Random: random,
	}

	// If it is a random sequence algorithm, shuffle the order once during initialization
	if algorithm == RandomSequenceAlgorithm {
		rswrr.shufflePeers()
	}

	return rswrr
}

// SelectRandomThreshold selection algorithm based on random threshold
func (r *RSWRR) SelectRandomThreshold() *peer.Peer {
	var best *peer.Peer
	total := 0

	for _, peer := range r.Peers {
		if peer.Down {
			continue
		}

		// Check max_fails and fail_timeout
		if peer.MaxFails > 0 && peer.Fails >= peer.MaxFails && 0-peer.Checked <= peer.FailTimeout {
			continue
		}

		// Check max_conns
		if peer.MaxConns > 0 && peer.Conns >= peer.MaxConns {
			continue
		}

		peer.CurrentWeight += peer.EffectiveWeight
		total += peer.EffectiveWeight

		if peer.EffectiveWeight < peer.Weight {
			peer.EffectiveWeight++
		}

		// Introduce randomness when weights are equal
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

// SelectRandomSequence selection algorithm based on random sequence
func (r *RSWRR) SelectRandomSequence() *peer.Peer {
	// Note: No longer shuffle before each selection, but shuffle once during initialization

	var best *peer.Peer
	total := 0

	for _, peer := range r.Peers {
		if peer.Down {
			continue
		}

		// Check max_fails and fail_timeout
		if peer.MaxFails > 0 && peer.Fails >= peer.MaxFails && 0-peer.Checked <= peer.FailTimeout {
			continue
		}

		// Check max_conns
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

// RunSchedule runs scheduling for specified rounds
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

// String returns a string representation of the current state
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
