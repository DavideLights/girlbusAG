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

type stallStyle struct {
	label              string
	light, cloth, dark int
}

var stalls = [...]stallStyle{
	{"FIORI", 0xffec9e, 0xff675e, 0x922c59},
	{"RADIO 01", 0x65ffff, 0xec51bb, 0x562b8f},
	{"GRANITA", 0xffffa4, 0x45d9be, 0x1d7080},
	{"LIBRI", 0xffcc77, 0xce4a57, 0x5f314f},
}

func marketStall(k game.PropKind) *image.RGBA {
	style := stalls[k-game.PropFlorist]
	p := streetPainter{image.NewRGBA(image.Rect(0, 0, 96, 64)), rand.New(rand.NewSource(int64(k)))}
	// Cabinet, back wall, illuminated recesses and a copper counter.
	p.box(8, 19, 80, 43, iron)
	p.box(10, 21, 76, 39, style.dark)
	p.box(14, 24, 68, 31, iron)
	for i := 0; i < 19; i++ {
		p.box(16, 26+i, 64, 1, blendRGB(style.dark, style.light, .75*math.Exp(-float64(i)/8)))
	}
	for _, x := range []int{9, 83} {
		p.box(x, 23, 3, 33, style.cloth)
		p.box(x, 25, 1, 33, cream)
	}
	p.box(10, 45, 76, 4, iron)
	p.box(8, 45, 80, 2, style.light)
	for i := 0; i < 12; i++ {
		p.box(13+6*i, 49, 5, 10, blendRGB(style.cloth, style.dark, .45))
	}
	p.box(10, 59, 76, 1, style.light)
	if k == game.PropRadio {
		for _, x := range []int{12, 68} {
			p.box(x, 28, 16, 30, iron)
			for _, y := range []int{35, 50} {
				p.oval(x+7, y, 6, 6, style.cloth)
				p.oval(x+7, y, 5, 5, iron)
				p.oval(x+7, y, 2, 2, style.light)
			}
		}
		p.oval(48, 35, 10, 9, iron)
		p.oval(48, 35, 6, 6, 0x714680)
		p.oval(48, 35, 5, 5, blackRecord)
		p.oval(48, 35, 2, 2, rose)
		p.box(30, 48, 36, 11, iron)
	} else if k == game.PropFlorist {
		for j := 0; j < 2; j++ {
			for i := 0; i < 5; i++ {
				x, y := 16+i*13, 36+j*10
				p.box(x+2, y, 7, 6, 0x873850)
				p.flowers(x, y, 10)
				for m := 0; m < 3; m++ {
					p.oval(x+m*3, y-3-p.Intn(3), 1, 1, []int{cream, rose, sun}[i%3])
				}
			}
		}
		p.flowers(0, 55, 18)
		p.flowers(78, 55, 15)
	} else if k == game.PropBooks {
		for _, y := range []int{35, 44, 57} {
			p.box(15, y, 66, 2, 0xa65847)
			for x := 16; x < 78; {
				h := 4 + p.Intn(5)
				width := 2 + p.Intn(3)
				p.box(x, y-h, width, h, []int{0x71a1b3, 0xce4651, 0x459373, 0xde8e58, cream}[p.Intn(5)])
				p.box(x, y-2, width, 1, sun)
				x += width + 1
			}
		}
	} else {
		for i := 0; i < 5; i++ {
			x := 17 + i*13
			p.box(x, 29, 10, 16, iron)
			p.box(x+1, 30, 8, 11, whiteGlass)
			p.box(x+1, 32, 8, 8, []int{rose, goldIce, 0x8fe555, 0x62cbff, 0xd66daa}[i])
			p.box(x+2, 31, 1, 7, cream)
			p.box(x+4, 41, 2, 3, cream)
		}
		p.box(25, 50, 45, 7, style.dark)
		for i := 0; i < 6; i++ {
			p.oval(30+7*i, 53, 2, 2, style.light)
		}
	}
	// Awning and sign.
	for i := 0; i < 11; i++ {
		x := 4 + i*8
		c := style.cloth
		if i%2 == 1 {
			c = cream
			if k == game.PropRadio {
				c = style.dark
			}
		}
		p.box(x, 16, 8, 10, iron)
		p.box(x, 17, 8, 6, c)
		p.box(x+1, 23, 6, 3, blendRGB(c, style.dark, .35))
		p.box(x+2, 18, 4, 1, blendRGB(c, cream, .5))
	}
	p.box(12, 2, 72, 16, iron)
	p.box(14, 3, 68, 14, style.cloth)
	p.box(15, 4, 66, 12, iron)
	for _, x := range []int{18, 76} {
		p.box(x, 9, 2, 2, style.light)
	}
	return p.RGBA
}

const (
	blackRecord = 0x291733
	whiteGlass  = 0xffe6cd
	goldIce     = 0xff9825
)

func (r *Renderer) drawStall(d *ebiten.Image, pr *game.MapProp, cx, cy float32, w *game.World) {
	i := pr.Kind - game.PropFlorist
	if r.stallSprites[i] == nil {
		r.stallSprites[i] = ebiten.NewImageFromImage(marketStall(pr.Kind))
	}
	s := stalls[i]
	x, y := snapPixel(pr.X-cx), snapPixel(pr.Y-cy)
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(x), float64(y))
	// Fade the canopy when it would hide a player or target.
	cover := game.Rect{X: pr.X - 6, Y: pr.Y - 12, W: 108, H: 45}
	obscured := cover.Contains(w.Player.X, w.Player.Y) || (w.Boss.Active && cover.Contains(w.Boss.X, w.Boss.Y))
	for j := range w.Girls {
		if cover.Contains(w.Girls[j].X, w.Girls[j].Y) {
			obscured = true
			break
		}
	}
	if obscured {
		op.ColorScale.ScaleAlpha(.28)
	}
	d.DrawImage(r.stallSprites[i], &op)
	if obscured {
		return
	}
	r.drawTextColored(d, s.label, int(x)+48-textPixelWidth(s.label, 1)/2, int(y)+2, pigment(s.light))
	if pr.Kind == game.PropRadio {
		for j := 0; j < 11; j++ {
			h := float32(4)
			if !r.Calm {
				h += float32(math.Round(3 * math.Sin(float64(r.tick*10+float32(j*2)))))
			}
			vector.DrawFilledRect(d, x+32+3*float32(j), y+57-h, 2, h, pigment(s.light), false)
		}
	}
	r.drawAdditiveBeam(d, x+48, y+19, 50, 17, pigment(s.cloth), .22)
}

func (r *Renderer) drawCats(d *ebiten.Image, w *game.World, cx, cy float32) {
	if !w.ExploreDistrict() {
		return
	}
	for i, cat := range w.Cats {
		x, y := snapPixel(cat.X-cx), snapPixel(cat.Y-cy)
		if x < -20 || x > 660 || y < 0 || y > 380 {
			continue
		}
		c := pigment([]int{0xff9a51, 0xffe5b3, 0x9e8caf, 0xe27970}[i%4])
		rect := func(dx, dy, b, h float32, col color.RGBA) { vector.DrawFilledRect(d, x+dx, y+dy, b, h, col, false) }
		tail := float32(0)
		if !r.Calm {
			tail = float32(math.Round(2 * math.Sin(float64(r.tick*5+float32(i)))))
		}
		rect(-10, 1, 10, 4, runInk)
		rect(-12, -2+tail, 4, 6-tail, runInk)
		rect(-11, -1+tail, 2, 4-tail, c)
		rect(-7, -6, 14, 12, runInk)
		rect(-6, -4, 12, 9, c)
		for _, off := range []float32{-6, 3} {
			rect(off, -10, 3, 5, runInk)
			rect(off+1, -8, 1, 4, c)
			rect(off+1, -3, 2, 2, runInk)
		}
		rect(-1, 0, 2, 1, runInk)
		rect(-5, 2, 10, 2, runCoral)
		if cat.Found {
			rect(-3, -16, 3, 3, runCoral)
			rect(1, -16, 3, 3, runCoral)
			rect(-2, -14, 5, 2, runCoral)
			rect(0, -12, 1, 1, runCoral)
		} else if math.Abs(float64(w.Player.X-cat.X))+math.Abs(float64(w.Player.Y-cat.Y)) < 125 {
			r.drawTextColored(d, "MIAO", int(x)-12, int(y)-27, runGold)
		}
	}
}

// Cables are behind the actors, so their small bulbs cannot obscure a shot.
func (r *Renderer) drawGarlands(d *ebiten.Image, w *game.World, cx, cy float32) {
	for _, span := range [][4]float32{
		{250, 220, 425, 238}, {482, 236, 542, 177}, {742, 177, 816, 239}, {883, 238, 1040, 214},
		{12, 303, 158, 307}, {231, 309, 288, 284},
		{165, 567, 349, 569}, {349, 569, 452, 545}, {452, 545, 607, 549},
		{678, 549, 809, 544}, {809, 544, 910, 572}, {910, 572, 1121, 546},
	} {
		x, y, dx, dy := span[0]-cx, span[1]-cy, span[2]-span[0], span[3]-span[1]
		if x+dx < 0 || x > 640 || y < -90 || y > 420 {
			continue
		}
		sag := min(21, dx*.14)
		point := func(t float32) (float32, float32) { return snapPixel(x + dx*t), snapPixel(y + dy*t + 4*t*(1-t)*sag) }
		a, b := point(0)
		for j := 1; j <= 10; j++ {
			u, v := point(float32(j) / 10)
			vector.StrokeLine(d, a, b, u, v, 1, Premul(37, 19, 53, 204), false)
			a, b = u, v
		}
		n := int(dx / 15)
		for j := 0; j < n; j++ {
			u, v := point((float32(j) + .5) / float32(n))
			c := pigment([]int{cream, sun, 0xffac94}[j%3])
			vector.DrawFilledRect(d, u-1, v, 2, 4, runInk, false)
			vector.DrawFilledRect(d, u-1, v+3, 2, 3, c, false)
			vector.DrawFilledRect(d, u-2, v+4, 4, 1, c, false)
			if w.DistrictEvent.Active != game.DistrictEventBlackout {
				r.drawAdditiveGlow(d, u, v+5, 9, c, .3+.22*min(w.RunTime/300, 1))
			}
		}
	}
}
