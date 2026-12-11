package robinson

const (
	Resting uint8 = iota
	Walking
	Working
	Eating
	Striking
	Scuttling
)

var poseFrames = [...]uint8{0, 12, 34, 45, 42, 44}

// Facing is south, west, north or east. Remaining is measured in simulation frames.
type ActorPose struct{ Facing, Action, Remaining uint8 }

func (p *ActorPose) start(from, to, width int, action uint8) {
	switch to - from {
	case 1:
		p.Facing = 3
	case -1:
		p.Facing = 1
	case width:
		p.Facing = 0
	case -width:
		p.Facing = 2
	}
	p.Action = action
	p.Remaining = poseFrames[action]
}
func (p *ActorPose) tick() {
	if p.Remaining > 0 {
		p.Remaining--
		if p.Remaining == 0 {
			p.Action = Resting
		}
	}
}
func (p ActorPose) valid() bool {
	return p.Facing < 4 && int(p.Action) < len(poseFrames) && p.Remaining <= poseFrames[p.Action]
}
func (p ActorPose) Progress() float64 {
	if p.Action == Resting {
		return 1
	}
	return 1 - float64(p.Remaining)/float64(poseFrames[p.Action])
}
