package bird

import (
	"math"
	"math/rand"
)

// Input is one tick of the outside world.
type Input struct {
	Perch    Point // where the bird should stand (its feet), screen pixels
	HasPerch bool
	Cursor   Point
	Click    bool
	Dragging bool
	CanvasW  int
	CanvasH  int
}

// Mode is what the bird is doing.
type Mode int

const (
	ModePerched Mode = iota
	ModeFlying
	ModeDragged
	ModeLanded
)

// Model is the bird's brain: it decides when to fly to a new window, when to
// chirp and how to stand. No Windows code lives here.
type Model struct {
	Skin   int
	Pos    Point
	Mode   Mode
	t      float64
	from   Point
	to     Point
	flyT   float64
	flyDur float64
	hopT   float64
	blink  float64
	blinkT float64
	chirpT float64
	preenT float64
	preen  float64
	idleT  float64
	notes  []Note
	perch  Point
	rnd    *rand.Rand
}

// NewModel starts the bird in the top right corner of a 1920x1080 screen.
func NewModel(seed int64) *Model {
	rnd := rand.New(rand.NewSource(seed))
	m := &Model{
		rnd:    rnd,
		Pos:    Point{X: 1820, Y: 40},
		blinkT: 1.5 + rnd.Float64()*3,
		flyDur: 0.55,
	}
	return m
}

// Chirp makes the bird sing and hop.
func (m *Model) Chirp(w, h int) {
	m.chirpT = 1.1
	m.hopT = 0.28
	for i := 0; i < 2; i++ {
		m.notes = append(m.notes, Note{
			X:     float64(w)*0.5 + (m.rnd.Float64()-0.5)*float64(w)*0.3,
			Y:     float64(h)*0.35 + m.rnd.Float64()*float64(h)*0.15,
			Life:  1,
			Drift: (m.rnd.Float64() - 0.5) * 26,
			Kind:  i % 2,
		})
	}
	if len(m.notes) > 10 {
		m.notes = m.notes[len(m.notes)-10:]
	}
}

// FlyTo sends the bird to a new perch, arcing across the screen.
func (m *Model) FlyTo(p Point) {
	if m.Mode == ModeDragged {
		return
	}
	dist := math.Hypot(p.X-m.Pos.X, p.Y-m.Pos.Y)
	if dist < 6 {
		m.Pos = p
		m.Mode = ModePerched
		return
	}
	m.from = m.Pos
	m.to = p
	m.flyT = 0
	m.flyDur = math.Min(0.9, 0.35+dist/1600)
	m.Mode = ModeFlying
}

// Update advances the bird by dt seconds.
func (m *Model) Update(dt float64, in Input) {
	if dt <= 0 {
		return
	}
	if dt > 0.1 {
		dt = 0.1
	}
	m.t += dt
	m.idleT += dt

	// Blinking.
	m.blinkT -= dt
	if m.blinkT <= 0 {
		m.blinkT = 2 + m.rnd.Float64()*4
		m.blink = 1
	}
	if m.blink > 0 {
		m.blink -= dt * 7
		if m.blink < 0 {
			m.blink = 0
		}
	}

	// Notes.
	keep := m.notes[:0]
	for _, n := range m.notes {
		n.Life -= dt * 0.7
		n.Y -= dt * 34
		n.X += n.Drift * dt
		if n.Life > 0 {
			keep = append(keep, n)
		}
	}
	m.notes = keep

	if m.chirpT > 0 {
		m.chirpT -= dt
	}
	if m.hopT > 0 {
		m.hopT -= dt
	}
	if in.Click {
		m.Chirp(in.CanvasW, in.CanvasH)
		m.idleT = 0
	}

	if in.Dragging {
		m.Mode = ModeDragged
		m.Pos = in.Cursor
		return
	}

	if m.Mode == ModeFlying {
		m.flyT += dt
		k := math.Min(1, m.flyT/m.flyDur)
		e := 1 - math.Pow(1-k, 2)
		arc := math.Sin(e * math.Pi)
		m.Pos = Point{
			X: m.from.X + (m.to.X-m.from.X)*e,
			Y: m.from.Y + (m.to.Y-m.from.Y)*e - arc*70,
		}
		if k >= 1 {
			m.Pos = m.to
			m.Mode = ModeLanded
			m.hopT = 0.22
		}
		return
	}

	// Follow the perch if the window moved or the user switched windows.
	if in.HasPerch {
		if m.Mode == ModeDragged || m.Mode == ModeLanded {
			m.Mode = ModePerched
			m.perch = in.Perch
			m.Pos = in.Perch
		} else if math.Hypot(in.Perch.X-m.perch.X, in.Perch.Y-m.perch.Y) > 5 {
			m.FlyTo(in.Perch)
		} else {
			m.Pos = in.Perch
		}
		m.perch = in.Perch
	}

	if m.Mode == ModePerched {
		// Preen now and then, and do tiny hops when bored.
		m.preenT -= dt
		if m.preenT <= 0 {
			m.preenT = 5 + m.rnd.Float64()*7
			m.preen = 1
		}
		if m.preen > 0 {
			m.preen -= dt * 1.4
			if m.preen < 0 {
				m.preen = 0
			}
		}
	}
}

// Pose builds the frame to draw.
func (m *Model) Pose(cursor Point, size float64) Pose {
	p := Pose{
		T:     m.t,
		Blink: m.blink,
		Preen: math.Max(0, m.preen),
		Notes: m.notes,
	}
	if m.chirpT > 0 {
		p.Chirp = math.Min(1, m.chirpT*1.4)
	}
	if m.hopT > 0 {
		p.Hop = math.Sin((1-m.hopT/0.28)*math.Pi) * 0.9
	}
	if m.Mode == ModeFlying {
		p.Flap = 0.5 + 0.5*math.Sin(m.t*26)
		p.Hop = 0.2
	}
	if m.Mode == ModePerched {
		p.Hop += (math.Sin(m.t*1.6) + 1) * 0.02
	}
	if m.idleT > 90 && m.Mode == ModePerched {
		p.Sleep = true
	}
	// Look toward the cursor, a little.
	if size > 0 {
		p.LookX = clampF((cursor.X-m.Pos.X)/260, -1, 1)
		p.LookY = clampF((cursor.Y-m.Pos.Y)/260, -1, 1)
	}
	return p
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Rect is a screen rectangle in pixels.
type Rect struct{ X, Y, W, H float64 }
