package vnswrr

import (
	"slices"
	"testing"

	"wrr/peer"
)

func TestScheduleRepeatsAcrossCycles(t *testing.T) {
	scheduler := New([]*peer.Peer{peer.NewPeer("a", 2), peer.NewPeer("b", 1)})
	want := []string{"a", "b", "a", "a", "b", "a", "a"}
	if got := scheduler.RunSchedule(len(want)); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if next := scheduler.Select(); next == nil || next.Name != "b" {
		t.Fatalf("expected b after the partial cycle, got %v", next)
	}
}

func TestEmptySequence(t *testing.T) {
	if got := New(nil).Select(); got != nil {
		t.Fatalf("expected no peer, got %v", got)
	}
}
