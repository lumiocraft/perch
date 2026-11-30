package bird

import "math"

// Skin is one bird.
type Skin struct {
	Key   string
	Name  string
	Blurb string
	Body  Color
	Wing  Color
	Belly Color
	Beak  Color
	Eye   Color
	Crest bool
}

// Skins lists every bird, in menu order.
var Skins = []Skin{
	{
		Key: "robin", Name: "Robin", Blurb: "a round little robin with a red chest",
		Body: RGB(0x9C7B63), Wing: RGB(0x7A5C48), Belly: RGB(0xE8703A), Beak: RGB(0xF2B33D), Eye: RGB(0x2A211C),
	},
	{
		Key: "blue", Name: "Blue", Blurb: "a bluebird, obviously",
		Body: RGB(0x6FA8E8), Wing: RGB(0x4C82C4), Belly: RGB(0xF4F8FF), Beak: RGB(0xF2C14E), Eye: RGB(0x1D2A3A),
	},
	{
		Key: "sunny", Name: "Sunny", Blurb: "a yellow finch with a tiny crest",
		Body: RGB(0xF7D45E), Wing: RGB(0xE0AE33), Belly: RGB(0xFFF3C4), Beak: RGB(0xE8894A), Eye: RGB(0x3A2C13), Crest: true,
	},
	{
		Key: "mint", Name: "Mint", Blurb: "a mint-green parakeet",
		Body: RGB(0x8FD9B6), Wing: RGB(0x5FB48F), Belly: RGB(0xE8FFF4), Beak: RGB(0xF0A24B), Eye: RGB(0x1D332B), Crest: true,
	},
	{
		Key: "plum", Name: "Plum", Blurb: "a dusky purple martin with a pale belly",
		Body: RGB(0x8E7CC3), Wing: RGB(0x6A58A0), Belly: RGB(0xF1EBFF), Beak: RGB(0xF2B33D), Eye: RGB(0x241B38),
	},
	{
		Key: "snow", Name: "Snow", Blurb: "a fluffy white dove with a crest",
		Body: RGB(0xF4F4F8), Wing: RGB(0xD3D6E2), Belly: RGB(0xFFFFFF), Beak: RGB(0xF2A06B), Eye: RGB(0x2A2A33), Crest: true,
	},
	{
		Key: "raven", Name: "Raven", Blurb: "a black raven with a violet sheen, no nonsense",
		Body: RGB(0x1B1626), Wing: RGB(0x2E2447), Belly: RGB(0x3A2F55), Beak: RGB(0xA855F7), Eye: RGB(0xF5E9FF), Crest: true,
	},
	{
		Key: "ember", Name: "Ember", Blurb: "a charcoal firebird with an orange glow",
		Body: RGB(0x2A1A18), Wing: RGB(0x4A2418), Belly: RGB(0xFF6A2B), Beak: RGB(0xFFC247), Eye: RGB(0xFFE9D0),
	},
}

// SkinByKey returns the skin with that key, or the first one.
func SkinByKey(key string) Skin {
	for _, s := range Skins {
		if s.Key == key {
			return s
		}
	}
	return Skins[0]
}

// Note is a floating musical note.
type Note struct {
	X, Y  float64
	Life  float64
	Drift float64
	Kind  int
}

// Pose is one frame of the bird.
type Pose struct {
	T     float64
	Flap  float64 // 0 folded, 1 fully flapping
	Hop   float64 // 0..1 height of a little hop
	LookX float64
	LookY float64
	Blink float64
	Chirp float64 // 0..1 beak open
	Preen float64 // 0..1 head turned to the wing
	Sleep bool
	Notes []Note
}

// Draw paints the bird with its feet at (cx, cy). size is the body height.
func Draw(c *Canvas, s Skin, p Pose, cx, cy, size float64) {
	u := size / 100
	hop := p.Hop * 14 * u
	feetY := cy - hop
	bodyR := 30 * u
	bodyCY := feetY - 26*u
	headR := 20 * u
	headCX := cx + 13*u - p.Preen*8*u
	headCY := bodyCY - 20*u + p.Preen*4*u

	// Legs.
	legCol := s.Beak
	c.Stroke(cx-6*u, bodyCY+16*u, cx-7*u, feetY-2*u, 2.2*u, legCol)
	c.Stroke(cx+6*u, bodyCY+16*u, cx+7*u, feetY-2*u, 2.2*u, legCol)
	for _, lx := range []float64{cx - 7*u, cx + 7*u} {
		c.Stroke(lx-4*u, feetY-1*u, lx+4*u, feetY-1*u, 1.8*u, legCol)
	}

	// Tail.
	tailWave := math.Sin(p.T*2.4) * 3 * u
	c.Poly([]Point{
		{cx - bodyR*0.85, bodyCY - 4*u},
		{cx - bodyR*0.85, bodyCY + 8*u},
		{cx - bodyR*1.9, bodyCY + 2*u + tailWave},
	}, s.Wing)

	// Body.
	c.Ellipse(cx, bodyCY, bodyR*0.95, bodyR*1.05, -0.12, s.Body)
	c.Ellipse(cx+3*u, bodyCY+4*u, bodyR*0.62, bodyR*0.72, -0.12, s.Belly)

	// Wing: folds against the body, lifts and beats while flying.
	wingAngle := -0.25 + p.Flap*1.15
	wx := cx - 4*u
	wy := bodyCY - 2*u
	c.Ellipse(wx, wy, bodyR*0.62, bodyR*0.42, wingAngle, s.Wing)
	c.Ellipse(wx-2*u, wy+2*u, bodyR*0.42, bodyR*0.24, wingAngle, s.Body.WithA(0.35))

	// Head.
	c.Circle(headCX, headCY, headR, s.Body)
	if s.Crest {
		c.Poly([]Point{
			{headCX - 4*u, headCY - headR*0.9},
			{headCX + 2*u, headCY - headR*0.9},
			{headCX - 1*u, headCY - headR*1.5},
		}, s.Wing)
	}
	// Belly colour creeps up the chest.
	c.Ellipse(headCX-2*u, headCY+headR*0.5, headR*0.7, headR*0.55, 0, s.Belly)

	// Beak.
	open := p.Chirp * 5 * u
	c.Poly([]Point{
		{headCX + headR*0.75, headCY - 2*u},
		{headCX + headR*1.55, headCY + 1*u},
		{headCX + headR*0.75, headCY + 4*u},
	}, s.Beak)
	if open > 0.5 {
		c.Poly([]Point{
			{headCX + headR*0.75, headCY + 4*u},
			{headCX + headR*1.35, headCY + 6*u + open*0.4},
			{headCX + headR*0.75, headCY + 7*u + open*0.5},
		}, s.Beak)
	}

	// Eye.
	eyeX := headCX + headR*0.34
	eyeY := headCY - headR*0.16
	if p.Sleep || p.Blink > 0.55 {
		c.Curve([]Point{{eyeX - 3.4*u, eyeY}, {eyeX, eyeY + 2*u}, {eyeX + 3.4*u, eyeY}}, 1.3*u, s.Eye)
	} else {
		c.Circle(eyeX, eyeY, 4.1*u, s.Eye)
		c.Circle(eyeX+p.LookX*1.4*u+1.2*u, eyeY+p.LookY*1.4*u-1.2*u, 1.5*u, Color{A: 1}.WithA(0.9).blend(0xFFFFFF))
	}

	// Cheek.
	c.Ellipse(headCX+headR*0.1, headCY+headR*0.35, 4*u, 2.6*u, 0, s.Belly.WithA(0.5))

	for _, n := range p.Notes {
		drawNote(c, n, 10*u)
	}
}

func drawNote(c *Canvas, n Note, size float64) {
	a := math.Min(1, n.Life*1.8)
	col := RGB(0x7C6BF0).WithA(a)
	s := size * (0.7 + 0.3*n.Life)
	x, y := n.X, n.Y
	// A note head, a stem and (for kind 1) a little flag.
	c.Ellipse(x, y, s*0.34, s*0.26, -0.3, col)
	c.Stroke(x+s*0.3, y-s*0.05, x+s*0.3, y-s*1.1, s*0.14, col)
	if n.Kind == 1 {
		c.Stroke(x+s*0.3, y-s*1.1, x+s*0.85, y-s*0.75, s*0.14, col)
	}
}

// blend tints a color toward a hex value, keeping its alpha.
func (c Color) blend(hex uint32) Color {
	o := RGB(hex)
	return Color{R: o.R, G: o.G, B: o.B, A: c.A}
}
