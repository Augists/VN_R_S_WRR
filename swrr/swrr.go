package swrr

import (
	"fmt"
	"strings"
	"wrr/peer"
)

// SWRR implements Nginx's smooth weighted round-robin algorithm
type SWRR struct {
	Peers []*peer.Peer
}

// New creates a new SWRR instance
func New(peers []*peer.Peer) *SWRR {
	// Initialize effective_weight to weight
	for _, peer := range peers {
		peer.EffectiveWeight = peer.Weight
	}
	return &SWRR{
		Peers: peers,
	}
}

// Select selects the next Peer
func (s *SWRR) Select() *peer.Peer {
	var best *peer.Peer
	total := 0

	for _, peer := range s.Peers {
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

// String returns a string representation of the current state
func (s *SWRR) String() string {
	var builder strings.Builder
	for _, peer := range s.Peers {
		builder.WriteString(
			fmt.Sprintf("%s[w:%d,ew:%d,cw:%d] ", peer.Name, peer.Weight, peer.EffectiveWeight, peer.CurrentWeight))
	}
	return builder.String()
}