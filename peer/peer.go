package peer

// Peer 表示一个服务器节点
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

// NewPeer 创建一个新的Peer实例
func NewPeer(name string, weight int) *Peer {
	return &Peer{
		Name:   name,
		Weight: weight,
	}
}

// Reset 重置Peer的状态
func (p *Peer) Reset() {
	p.EffectiveWeight = p.Weight
	p.CurrentWeight = 0
	p.Fails = 0
	p.Conns = 0
	p.Down = false
	p.Checked = 0
}