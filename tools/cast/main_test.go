package main

import (
	"image"
	"image/png"
	"os"
	"testing"
)

// Pixel comparison catches stale game assets after changing the shared drawing code.
func TestCastExports(t *testing.T) {
	check := func(path string, art image.Image, offset int) {
		f, err := os.Open("../../assets/sprites/" + path + ".png")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		img, err := png.Decode(f)
		if err != nil {
			t.Fatal(err)
		}
		for y := 0; y < art.Bounds().Dy(); y++ {
			for x := 0; x < art.Bounds().Dx(); x++ {
				a, b, c, d := img.At(x+offset, y).RGBA()
				aa, bb, cc, dd := art.At(x, y).RGBA()
				if a != aa || b != bb || c != cc || d != dd {
					t.Fatalf("stale %s at (%d,%d), rerun go run ./tools/cast", path, x+offset, y)
				}
			}
		}
	}
	testStrips := func(looks []look, dim, count int, paint func(look, int) *image.RGBA) {
		for _, l := range looks {
			n := count
			if l.player() {
				n = 11
			}
			for j := 0; j < n; j++ {
				f := paint(l, j)
				check("characters/linea_"+l.name, f, j*dim)
				for a := 0; a < dim; a++ {
					if f.RGBAAt(a, 0).A > 0 || f.RGBAAt(a, dim-1).A > 0 || f.RGBAAt(0, a).A > 0 || f.RGBAAt(dim-1, a).A > 0 {
						t.Errorf("edge clipping %s %d (%d)", l.name, j, a)
						break
					}
				}
			}
		}
	}
	testStrips(cast, size, 9, frame)
	testStrips(campus, size, 9, frame)
	testStrips(outfits, size, 11, frame)
	testStrips(bosses, bossSize, 4, bossFrame)
	check("world/bus_linea", shuttle(false), 0)
	check("world/bus_linea_gold", shuttle(true), 0)
}

func TestEmoEyesStayClear(t *testing.T) {
	for _, l := range cast {
		if l.name != "emo" {
			continue
		}
		for i, bob := range []int{0, 1, 0, 0, -1, -1, 0, -1, -1} {
			f := frame(l, i)
			for _, x := range []int{18, 25} {
				if i >= 3 {
					x += 2
				}
				for y := 14; y <= 17; y++ {
					for dx := -1; dx <= 1; dx++ {
						want := ink
						if y == 15 && dx == 0 {
							want = white
						}
						if y == 17 && dx >= 0 {
							want = l.gloss
						}
						if i == 2 && y != 16 {
							want = skin
						}
						c := f.RGBAAt(x+dx, 1+bob+y)
						if int(c.R)<<16|int(c.G)<<8|int(c.B) != want {
							t.Fatalf("eye covered in pose %d at %d,%d", i, x+dx, y)
						}
					}
				}
			}
		}
		return
	}
	t.Fatal("missing Emo")
}
