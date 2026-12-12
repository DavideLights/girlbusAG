package render

import (
	"image"
	"image/color"
	"math"
	"math/rand"

	"girlbusAG/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The scenery is painted once in world pixels. Its random stream never touches gameplay.
type streetPainter struct {
	*image.RGBA
	*rand.Rand
}

const (
	iron  = 0x34203e
	trim  = 0x743c58
	rose  = 0xff5485
	sun   = 0xffc26e
	cream = 0xffedb5
	ivy   = 0x275053
)

func pigment(c int) color.RGBA { return color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), 255} }
func blendRGB(a, b int, t float64) int {
	t = math.Min(1, math.Max(0, t))
	v := 0
	for _, s := range []int{0, 8, 16} {
		v |= int(float64((a>>s)&255)*(1-t)+float64((b>>s)&255)*t) << s
	}
	return v
}
func (p streetPainter) box(x, y, w, h, c int) {
	a := pigment(c)
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			p.SetRGBA(i, j, a)
		}
	}
}
func (p streetPainter) flowers(x, y, width int) {
	p.box(x, y, width, 6, iron)
	p.box(x+1, y, width-2, 4, 0xb35457)
	p.box(x, y, width, 1, sun)
	for i := 0; i < width*2; i++ {
		xx, yy := x+p.Intn(width), y-p.Intn(7)
		p.box(xx-1, yy, 3, 3, ivy)
		p.box(xx, yy, 2, 1, 0x82a34b)
	}
	for i := 0; i < width/3; i++ {
		xx, yy := x+p.Intn(width), y-p.Intn(7)
		p.box(xx, yy, 3, 2, rose)
		p.box(xx+1, yy-1, 1, 2, 0xffc0b9)
	}
	for j := 0; j < 3; j++ {
		xx := x + p.Intn(width)
		for i := 0; i < 4+p.Intn(6); i++ {
			p.box(xx+i%2, y+i, 2, 2, ivy)
			p.box(xx+i%2, y+i, 1, 1, 0x88af54)
		}
	}
}
func (p streetPainter) balcony(x, y int, shade int) {
	p.box(x, y, 96, 59, shade)
	for i := 0; i < 64; i++ {
		p.box(x+p.Intn(91), y+p.Intn(55), 5, 2, blendRGB(shade, trim, .18))
	}
	p.box(x, y, 3, 59, trim)
	p.box(x+93, y, 3, 59, trim)
	p.box(x, y+6, 96, 3, trim)
	p.box(x, y+6, 96, 1, cream)
	for _, z := range []int{x + 10, x + 39, x + 68} {
		p.box(z-4, y+12, 26, 34, iron)
		p.box(z-3, y+13, 24, 32, trim)
		p.box(z-5, y+10, 28, 3, 0xffba8c)
		for _, side := range []int{z - 4, z + 18} {
			p.box(side, y+14, 5, 28, 0x39465f)
			for j := 0; j < 7; j++ {
				p.box(side, y+15+j*4, 4, 1, 0x737087)
			}
		}
		light := p.Intn(3) != 0
		for j := 0; j < 3; j++ {
			for k := 0; k < 2; k++ {
				c := []int{0xea7566, 0xffac66, 0xffdb8b}[j]
				if !light {
					c = []int{0x473355, 0x795270, 0xb76982}[j]
				}
				p.box(z+2+7*k, y+15+9*j, 6, 8, c)
				p.box(z+2+7*k, y+15+9*j, 1, 7, blendRGB(c, cream, .5))
			}
		}
	}
	p.box(x+4, y+44, 88, 7, trim)
	p.box(x+2, y+43, 92, 3, 0xffb075)
	for i := 0; i < 22; i++ {
		p.box(x+5+i*4, y+34, 1, 10, iron)
	}
	p.box(x+3, y+33, 90, 2, iron)
	p.box(x+3, y+32, 90, 1, sun)
	for i := 0; i < 3; i++ {
		p.flowers(x+8+i*29, y+39, 19)
	}
}
func (p streetPainter) rail(x, y int) {
	p.box(x, y, 80, 2, iron)
	p.box(x, y-1, 80, 1, 0xffb080)
	for i := 0; i < 4; i++ {
		a := x + i*20
		p.box(a, y, 2, 18, iron)
		for j := 0; j < 16; j++ {
			p.box(a+2+j, y+1+j, 2, 1, iron)
			p.box(a+2+j, y+16-j, 2, 1, iron)
		}
	}
	p.box(x-3, y-3, 8, 23, iron)
	p.box(x-2, y-2, 6, 21, 0xbc7376)
	p.box(x-2, y-2, 2, 21, 0xffbc8c)
	p.box(x-4, y-4, 10, 3, iron)
	p.box(x-3, y-4, 8, 2, 0xffc899)
	p.box(x, y+18, 80, 3, iron)
	p.flowers(x+29, y+1, 22)
}

func paintNaviglio(props []game.MapProp) *image.RGBA {
	p := streetPainter{image.NewRGBA(image.Rect(0, 0, game.ArenaWidth, game.ArenaHeight+96)), rand.New(rand.NewSource(1729))}
	// Top margin for the balconies, bottom margin for the water.
	for y := -56; y < 680; y += 5 {
		for x := -12 + p.Intn(12); x < 1280; {
			width := 9 + p.Intn(6)
			base := 0x68567c
			if y < 144 || y >= 545 {
				base = 0xa16f80
			}
			if y < 0 {
				base = 0x583956
			}
			t := float64(p.Intn(9)) * .015
			warm := math.Pow(.5+.5*math.Sin(float64(x+y/2)*.018), 5)
			t += warm * .19
			if y > 70 && y < 175 {
				t += .30 * math.Pow(.5+.5*math.Sin(float64(x)*.057), 3) * float64(175-y) / 105
			}
			c := blendRGB(base, 0xffb075, t)
			p.box(x, y+56, width, 5, blendRGB(c, iron, .21))
			p.box(x, y+56, width-1, 4, c)
			p.box(x, y+56, width-2, 1, blendRGB(c, cream, .07))
			if p.Intn(5) == 0 {
				p.box(x+2, y+58, width/2, 1, blendRGB(c, cream, .08))
			}
			x += width
		}
	}
	p.gardens()
	for _, pr := range props {
		if pr.Y == 8 && pr.W == 96 {
			shades := [...]int{0xcf796d, 0xc96c75, 0x95618a, 0xe68c71}
			p.shopWall(int(pr.X), shades[int(pr.Kind)%len(shades)], pr.Kind)
		}
	}
	for _, y := range []int{144, 544} {
		p.box(0, y+56, 1280, 2, trim)
		for x := 0; x < 1280; x += 16 {
			p.box(x, y+55, 15, 2, 0xd39886)
		}
		for _, x := range []int{232, 512, 736, 1008} {
			for j := 0; j < 7; j++ {
				p.box(x+j*7, y+61, 4, 22, 0xc49994)
			}
		}
	}
	for y := 680; y < 760; y++ {
		for x := 0; x < 1280; {
			n := 2 + p.Intn(13)
			base := blendRGB(0x252044, 0x276084, p.Float64()*.78)
			a := float64(x + p.Intn(18) - 9)
			glow := math.Pow(.5+.5*math.Cos(a*math.Pi/80), 9)
			tint := []int{sun, rose, 0x5ff1ea, 0xff9764}[(x+80)/160%4]
			p.box(x, y+56, n, 1, blendRGB(base, tint, glow*p.Float64()))
			x += n
		}
	}
	for x := 0; x < 1280; x += 80 {
		p.rail(x, 714)
	}
	return p.RGBA
}

func (r *Renderer) drawEvening(d *ebiten.Image, w *game.World, cx, cy float32) {
	night := clampF((w.RunTime-45)/300, 0, 1)
	vector.DrawFilledRect(d, 0, 0, 640, 360, Premul(28, 20, 78, uint8(12+night*80)), false)
	for _, l := range w.Lights {
		x, y := l.X-cx, l.Y-cy
		if x < -100 || x > 740 || y < -100 || y > 460 {
			continue
		}
		if l.Kind == game.LightStreetlamp || l.Kind == game.LightShopWindow || l.Kind == game.LightNeonSign {
			c := color.RGBA{l.R, l.G, l.B, 255}
			r.drawAdditiveGlow(d, x, y, 39, c, .12+.17*night)
			r.drawAdditiveBeam(d, x+6, y+34, 30, 50, c, .09+.13*night)
		}
	}
	if !r.Calm {
		for i := 0; i < 32; i++ {
			phase := frac32(float32(i)*.618 + r.tick*.16)
			x := float32(327+608*(i%2)+i*31%117-55) - cx + phase*66 + float32(math.Sin(float64(phase*9+float32(i))))*7
			y := float32(272+i*59%46) - cy + phase*102
			if x < 0 || x > 640 || y < 0 || y > 360 {
				continue
			}
			c := rose
			if i%2 != 0 {
				c = sun
			}
			vector.DrawFilledRect(d, x, y, 3, 1, PremulColor(pigment(c), uint8(176*math.Sin(float64(phase)*math.Pi))), false)
		}
	}
	if cy < 305 || r.Calm {
		return
	}
	for i := 0; i < 95; i++ {
		x := float32(i*101%1280) - cx
		if x < -20 || x > 640 {
			continue
		}
		wave := float32(math.Sin(float64(r.tick*2 + float32(i))))
		vector.DrawFilledRect(d, x+wave*4, 684+float32(i*7%68)-cy, float32(i%8+3), 1, Premul(255, 215, 179, uint8(70+wave*60)), false)
	}

	// Paper boats below the railing, outside the playable street.
	for i, ink := range [...]color.RGBA{runGold, runTeal, runPink, runCream} {
		cycle := frac32(float32(i)*.25 + .09 + r.tick/78)
		x := snapPixel(cycle*(game.ArenaWidth+60) - 30 - cx)
		if x < -22 || x > game.ScreenWidth+22 {
			continue
		}
		wave := math.Sin(float64(r.tick*2.2 + float32(i)*2))
		y := snapPixel(687 + float32(wave) - cy)
		drawPaperBoat(d, x, y, ink, float32(wave))
	}
}

func drawPaperBoat(d *ebiten.Image, x, y float32, ink color.RGBA, wave float32) {
	// Reflected paper folds split into progressively shorter ripples.
	vector.DrawFilledRect(d, x-17, y+6, 25, 1, PremulColor(ink, 146), false)
	vector.DrawFilledRect(d, x-22, y+8, 12, 1, PremulColor(ink, 108), false)
	for i := float32(0); i < 4; i++ {
		vector.DrawFilledRect(d, x-7+i+snapPixel(wave*(i+1)), y+8+i*2, 14-2*i, 1, PremulColor(ink, 124-uint8(i)*27), false)
	}
	for i := float32(0); i < 5; i++ {
		vector.DrawFilledRect(d, x-1-i, y-5+i, 2+i*2, 1, runCream, false)
		vector.DrawFilledRect(d, x, y-5+i, 1+i, 1, ink, false)
		vector.DrawFilledRect(d, x-10+i, y+i, 20-2*i, 1, ink, false)
		vector.DrawFilledRect(d, x-10+i, y+i, 10-i*2, 1, runCream, false)
	}
	vector.DrawFilledRect(d, x-6, y+5, 12, 1, runInk, false)
}
