package bird

import (
	"math"
	"testing"
)

func tick(m *Model, n int, in Input) {
	for i := 0; i < n; i++ {
		m.Update(1.0/30, in)
	}
}

func TestSkinsDrawSomething(t *testing.T) {
	for _, s := range Skins {
		c := NewCanvas(120, 120, 2)
		Draw(c, s, Pose{}, 60, 84, 76)
		img := c.Downsample()
		opaque := 0
		for p := 3; p < len(img.Pix); p += 4 {
			if img.Pix[p] > 0 {
				opaque++
			}
		}
		if opaque < 200 {
			t.Fatalf("skin %s drew %d opaque pixels", s.Key, opaque)
		}
	}
}

func TestFliesToNewPerch(t *testing.T) {
	m := NewModel(3)
	in := Input{Perch: Point{X: 900, Y: 10}, HasPerch: true, Cursor: Point{X: -100, Y: -100}}
	tick(m, 120, in)
	if math.Abs(m.Pos.X-900) > 4 || math.Abs(m.Pos.Y-10) > 4 {
		t.Fatalf("bird did not settle on the perch: %v", m.Pos)
	}
	in.Perch = Point{X: 120, Y: 30}
	m.Update(1.0/30, in)
	if m.Mode != ModeFlying {
		t.Fatalf("bird did not take off when the window changed, mode=%v", m.Mode)
	}
	tick(m, 120, in)
	if math.Abs(m.Pos.X-120) > 4 || math.Abs(m.Pos.Y-30) > 4 {
		t.Fatalf("bird did not land on the new perch: %v", m.Pos)
	}
}

func TestChirpAndBlink(t *testing.T) {
	m := NewModel(5)
	m.Chirp(200, 160)
	if len(m.Pose(Point{}, 60).Notes) == 0 {
		t.Fatal("chirp made no notes")
	}
	if m.Pose(Point{}, 60).Chirp <= 0 {
		t.Fatal("chirp pose was not set")
	}
	sawBlink := false
	for i := 0; i < 900; i++ {
		m.Update(1.0/30, Input{Perch: Point{X: 300, Y: 20}, HasPerch: true, Cursor: Point{X: 0, Y: 0}})
		if m.Pose(Point{}, 60).Blink > 0 {
			sawBlink = true
		}
	}
	if !sawBlink {
		t.Fatal("bird never blinked")
	}
}

func TestLooksTowardCursor(t *testing.T) {
	m := NewModel(7)
	m.Pos = Point{X: 500, Y: 100}
	right := m.Pose(Point{X: 900, Y: 100}, 60)
	left := m.Pose(Point{X: 100, Y: 100}, 60)
	if !(right.LookX > 0 && left.LookX < 0) {
		t.Fatalf("look did not follow the cursor: right=%v left=%v", right.LookX, left.LookX)
	}
}
