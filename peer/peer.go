package peer

// Peer represents a server node
type Peer struct {
	Name            string
	Weight          int
	EffectiveWeight int
	CurrentWeight   int
	MaxFails        int
	Fails           int
	MaxConns        int
	Conns           int
	Down            bool
	FailTimeout     int
	Checked         int
}

// NewPeer creates a new Peer instance
func NewPeer(name string, weight int) *Peer {
	return &Peer{
		Name:   name,
		Weight: weight,
	}
}

// Reset resets the Peer's state
func (p *Peer) Reset() {
	p.EffectiveWeight = p.Weight
	p.CurrentWeight = 0
	p.Fails = 0
	p.Conns = 0
	p.Down = false
	p.Checked = 0
}