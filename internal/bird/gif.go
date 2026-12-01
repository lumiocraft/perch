package bird

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"sort"
)

// Bar is a fake window title bar for the demo frames.
type Bar struct {
	X, Y, W, H float64
}

// Frame renders one demo frame with fake window title bars.
func Frame(m *Model, w, h int, bars []Bar, cursor *Point) *image.NRGBA {
	c := NewCanvas(w, h, 3)
	c.Fill(0, 0, float64(w), float64(h), RGB(0xF4EFE6), func(x, y float64) bool { return true })
	for _, b := range bars {
		c.RoundRect(b.X, b.Y, b.X+b.W, b.Y+b.H, 8, RGB(0xE3DCCB))
		c.RoundRect(b.X, b.Y, b.X+b.W, b.Y+b.H*0.55, 8, RGB(0xEDE7D8))
		for i := 0; i < 3; i++ {
			c.Circle(b.X+14+float64(i)*11, b.Y+b.H*0.5, 3.2, RGB(0xC9BFA8))
		}
	}
	Draw(c, Skins[m.Skin], m.Pose(Point{}, 0), m.Pos.X, m.Pos.Y, 100)
	if cursor != nil {
		drawCursor(c, cursor.X, cursor.Y, 18)
	}
	return c.Downsample()
}

// WriteDemoGIF renders the README clip: the bird perches on a window, the
// window goes away, it flies to the next one and chirps.
func WriteDemoGIF(path string, skinIndex int) error {
	const (
		w   = 320
		h   = 240
		fps = 20
	)
	m := NewModel(5)
	m.Skin = skinIndex
	m.Pos = Point{X: w - 20, Y: 10}
	barA := Bar{X: 16, Y: 168, W: 288, H: 40}
	barB := Bar{X: 16, Y: 96, W: 288, H: 40}

	var raw []*image.NRGBA
	total := 7.0
	dt := 1.0 / fps
	chirped := false

	for f := 0; f < int(total*fps); f++ {
		t := float64(f) * dt
		var cursor *Point
		in := Input{Cursor: Point{X: -500, Y: -500}, CanvasW: w, CanvasH: h}
		bars := []Bar{barA}
		if t >= 2.4 {
			bars = []Bar{barB}
			in.Perch = Point{X: barB.X + barB.W - 60, Y: barB.Y}
		} else {
			in.Perch = Point{X: barA.X + barA.W - 60, Y: barA.Y}
		}
		in.HasPerch = true
		if t >= 4.6 {
			c := Point{X: m.Pos.X + 18, Y: m.Pos.Y - 20}
			cursor = &c
			in.Cursor = c
			if !chirped && t > 5.4 {
				in.Click = true
				chirped = true
			}
		}
		m.Update(dt, in)
		img := Frame(m, w, h, bars, cursor)
		raw = append(raw, img)
	}

	pal := buildPalette(raw)
	var frames []*image.Paletted
	for _, r := range raw {
		p := image.NewPaletted(r.Bounds(), pal)
		draw.Draw(p, p.Bounds(), r, image.Point{}, draw.Src)
		frames = append(frames, p)
	}
	fh, err := os.Create(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	delays := make([]int, len(frames))
	for i := range delays {
		delays[i] = 100 / fps
	}
	return gif.EncodeAll(fh, &gif.GIF{
		Image:     frames,
		Delay:     delays,
		LoopCount: 0,
		Config:    image.Config{ColorModel: pal, Width: w, Height: h},
	})
}

// WriteSheet renders every bird in one row.
func WriteSheet(path string) error {
	cell := 150
	w := cell * len(Skins)
	h := 170
	c := NewCanvas(w, h, 3)
	c.Fill(0, 0, float64(w), float64(h), RGB(0xF4EFE6), func(x, y float64) bool { return true })
	c.Ellipse(float64(w)/2, float64(h)*0.9, float64(w)*0.42, 7, 0, RGB(0xE3DCCB))
	for i, s := range Skins {
		sub := NewCanvas(cell, h, 3)
		p := Pose{T: float64(i) * 1.4}
		Draw(sub, s, p, float64(cell)/2, float64(h)*0.84, 92)
		blit(c, sub.Downsample(), i*cell, 0)
	}
	fh, err := os.Create(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	return png.Encode(fh, c.Downsample())
}

func blit(c *Canvas, img *image.NRGBA, ox, oy int) {
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			o := img.PixOffset(x, y)
			a := float64(img.Pix[o+3]) / 255
			if a == 0 {
				continue
			}
			col := Color{
				R: float64(img.Pix[o]) / 255,
				G: float64(img.Pix[o+1]) / 255,
				B: float64(img.Pix[o+2]) / 255,
				A: a,
			}
			ss := c.SS
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px := (ox+x)*ss + sx
					py := (oy+y)*ss + sy
					if px < 0 || py < 0 || px >= c.W*ss || py >= c.H*ss {
						continue
					}
					c.blendAt(px, py, col, 1)
				}
			}
		}
	}
}

func drawCursor(c *Canvas, x, y, s float64) {
	outline := RGB(0x2A211C)
	white := RGB(0xFFFFFF)
	pts := []Point{
		{x, y}, {x, y + s*1.05}, {x + s*0.28, y + s*0.80}, {x + s*0.46, y + s*1.18},
		{x + s*0.62, y + s*1.10}, {x + s*0.44, y + s*0.72}, {x + s*0.78, y + s*0.69},
	}
	c.Poly(pts, outline)
	inner := make([]Point, len(pts))
	for i, p := range pts {
		inner[i] = Point{x + (p.X-x)*0.74 + s*0.13, y + (p.Y-y)*0.74 + s*0.10}
	}
	c.Poly(inner, white)
}

// buildPalette picks the 255 most used colors across all frames, so the GIF
// uses only colors the drawing really has and needs no dithering.
func buildPalette(imgs []*image.NRGBA) color.Palette {
	count := map[uint32]int{}
	for _, im := range imgs {
		for i := 0; i+3 < len(im.Pix); i += 4 {
			count[uint32(im.Pix[i])<<16|uint32(im.Pix[i+1])<<8|uint32(im.Pix[i+2])]++
		}
	}
	keys := make([]uint32, 0, len(count))
	for k := range count {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if count[keys[i]] != count[keys[j]] {
			return count[keys[i]] > count[keys[j]]
		}
		return keys[i] < keys[j]
	})
	if len(keys) > 255 {
		keys = keys[:255]
	}
	pal := make(color.Palette, 0, len(keys))
	for _, k := range keys {
		pal = append(pal, color.RGBA{uint8(k >> 16), uint8(k >> 8), uint8(k), 255})
	}
	return pal
}
