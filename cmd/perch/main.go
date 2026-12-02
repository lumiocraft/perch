// Command perch puts a little bird on the title bar of whatever window
// you are using. Switch windows and it flies across to the new one; click it
// and it chirps.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/lumiocraft/perch/internal/bird"
)

// version is stamped by build.ps1 / the release workflow; the default
// matches the latest released changelog entry so plain `go build` (as
// the README shows) still reports a real version.
var version = "1.2.1"

type options struct {
	Scale float64
	Skin  string
}

func main() {
	var (
		showVersion = flag.Bool("version", false, "print the version and exit")
		scale       = flag.Float64("scale", 0, "size override (0.7 small, 1 medium, 1.5 large)")
		skinKey     = flag.String("skin", "", "bird to start with (robin, sparrow, sunny, olive, rose, snow, raven, ember)")
		selftest    = flag.Bool("selftest", false, "run a short self-test of the renderer and model, then exit")
		makeGIF     = flag.Bool("gif", false, "render the demo GIF and bird sheet into assets/ and exit")
	)
	flag.Parse()

	if *showVersion {
		fmt.Println("perch", version)
		return
	}
	if *makeGIF {
		if err := writeAssets("assets"); err != nil {
			fmt.Fprintln(os.Stderr, "gif:", err)
			os.Exit(1)
		}
		fmt.Println("wrote assets/demo.gif and assets/birds.png")
		return
	}
	if *selftest {
		if err := selftestAll(); err != nil {
			fmt.Fprintln(os.Stderr, "selftest failed:", err)
			os.Exit(1)
		}
		fmt.Println("selftest ok: renderer, model and overlay frames")
		return
	}
	if *scale != 0 && (*scale < 0.7 || *scale > 1.5) {
		fmt.Fprintln(os.Stderr, "perch: -scale must be between 0.7 and 1.5 (0 uses your saved size)")
		os.Exit(2)
	}

	if err := runOverlay(version, options{Scale: *scale, Skin: *skinKey}); err != nil {
		fmt.Fprintln(os.Stderr, "perch:", err)
		os.Exit(1)
	}
}

func writeAssets(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := bird.WriteDemoGIF(filepath.Join(dir, "demo.gif"), 0); err != nil {
		return err
	}
	return bird.WriteSheet(filepath.Join(dir, "birds.png"))
}

func selftestAll() error {
	for i := range bird.Skins {
		c := bird.NewCanvas(120, 120, 2)
		bird.Draw(c, bird.Skins[i], bird.Pose{}, 60, 84, 76)
		img := c.Downsample()
		opaque := 0
		for p := 3; p < len(img.Pix); p += 4 {
			if img.Pix[p] > 0 {
				opaque++
			}
		}
		if opaque < 200 {
			return fmt.Errorf("skin %s drew almost nothing", bird.Skins[i].Key)
		}
	}
	m := bird.NewModel(1)
	for i := 0; i < 240; i++ {
		m.Update(1.0/30, bird.Input{
			Perch:    bird.Point{X: 900, Y: 12},
			HasPerch: true,
			Cursor:   bird.Point{X: 400, Y: 400},
			CanvasW:  240,
			CanvasH:  200,
		})
	}
	if math.IsNaN(m.Pos.X) || math.IsNaN(m.Pos.Y) || m.Pos.Y > 4000 {
		return fmt.Errorf("bird position went bad: %v", m.Pos)
	}
	m.Chirp(240, 200)
	if len(m.Pose(bird.Point{}, 76).Notes) == 0 {
		return fmt.Errorf("chirp made no notes")
	}
	return selftestOverlay()
}
