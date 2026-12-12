package render

import (
	"girlbusAG/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image"
	"image/color"
	"math"
	"math/rand"
)

var campusCast = game.Lines[1].Cast
var campusInk = [4]color.RGBA{runLilac, runSky, runPink, runTeal}

// The camera can pan above the doors and below the last walkable row.
func paintAtrium() *image.RGBA {
	p := streetPainter{image.NewRGBA(image.Rect(0, 0, 1280, 816)), rand.New(rand.NewSource(22))}
	b := p.box
	const frame = 0x392745
	const brass = 0xfdc478
	const deep = 0x504368
	for y := 0; y < 816; y += 32 {
		for x := 0; x < 1280; x += 32 {
			c := []int{0xc99f97, 0xcda59c, 0xcfaaa0, 0xd1aaa2}[p.Intn(4)]
			if (x/64+y/64)%2 == 0 {
				c = blendRGB(c, 0x966491, .13)
			}
			if x < 64 || x >= 1216 || y > 736 {
				c = 0x876b87
			}
			b(x, y, 32, 32, blendRGB(c, deep, .26))
			b(x+1, y+1, 31, 31, c)
			b(x+1, y+1, 31, 1, blendRGB(c, cream, .32))
			for j := 0; j < 5; j++ {
				b(x+1+p.Intn(26), y+3+p.Intn(27), p.Intn(4)+1, 1, blendRGB(c, cream, .18))
			}
			if x%64 == 0 && y%64 == 0 {
				p.oval(x, y, 3, 3, 0x986883)
				p.oval(x, y, 1, 1, brass)
			}
		}
	}
	for _, x := range []int{56, 294, 974, 1212} {
		b(x, 0, 12, 816, 0x96657a)
		b(x+2, 0, 8, 816, 0xffd393)
		b(x+4, 0, 4, 816, 0x896084)
		for y := 0; y < 816; y += 32 {
			b(x+4, y, 4, 6, 0xffe6ac)
		}
	}
	for _, y := range []int{112, 718} {
		b(0, y, 1280, 10, 0x795372)
		b(0, y+2, 1280, 6, brass)
		b(0, y+4, 1280, 2, 0xa26573)
	}
	// Mosaic compass, campus seal and open book.
	for i, rad := range []int{112, 109, 105, 95, 92, 86, 81, 75, 71} {
		p.oval(640, 416, rad, rad*3/4, []int{0x90637b, 0xf5c584, 0x846181, 0xeabe87, 0x916777, 0xe7ac80, 0x885975, 0xd49377, 0x785373}[i])
	}
	for j := 0; j < 32; j++ {
		a := float64(j) * math.Pi / 16
		x, y := 640+int(100*math.Cos(a)), 416+int(75*math.Sin(a))
		p.oval(x, y, 2, 2, brass)
	}
	for s := -1; s <= 1; s += 2 {
		for i := 1; i < 40; i++ {
			dy := int(6 * math.Sin(math.Pi*float64(i)/48))
			x := 640 + s*i
			b(x, 406-dy, 1, 32, 0xc98a77)
			b(x, 401-dy, 1, 31, 0xffd596)
			b(x, 405-dy, 1, 25, 0xad6a73)
			if i > 5 && i < 34 {
				for j := 0; j < 3; j++ {
					b(x, 411-dy+j*6, 1, 1, 0xf6c482)
				}
			}
		}
	}
	for i := 0; i < 11; i++ {
		b(640-i, 381+i*2, 2*i+1, 2, brass)
	}
	// The north arcade, high glazed roof, brass frames and paired entrance doors.
	b(0, 0, 1280, 110, frame)
	for i := 0; i < 10; i++ {
		x := i * 128
		for y := 0; y < 95; y++ {
			b(x+4, y, 120, 1, blendRGB(0x4ab3d2, 0xffdfac, float64(y)/92))
		}
		for j := 0; j < 10; j++ {
			h := 12 + p.Intn(41)
			b(x+4+j*12, 95-h, 12, h, 0x987395)
			for k := 0; k < h-4; k += 6 {
				b(x+6+j*12, 98-h+k, 3, 2, 0xeeac96)
			}
		}
		for y := 0; y < 96; y++ {
			b(x+88-y/2, y, 16, 1, 0xffdbac)
			b(x+110-y/2, y, 4, 1, 0xffdfbc)
		}
		for j := 0; j < 5; j++ {
			b(x+j*30+3, 0, 4, 96, deep)
			b(x+j*30+4, 0, 1, 96, 0xe3927d)
		}
		for _, y := range []int{16, 39, 62, 90} {
			b(x, y, 128, 5, frame)
			b(x, y, 128, 1, brass)
		}
		b(x-5, 0, 14, 103, frame)
		b(x-3, 0, 8, 103, 0x8c5977)
		b(x, 0, 2, 99, brass)
		if i%3 == 1 {
			b(x+20, 29, 89, 80, frame)
			b(x+24, 33, 81, 72, brass)
			for j := 0; j < 2; j++ {
				u := x + 26 + 40*j
				b(u, 36, 38, 69, deep)
				b(u+2, 39, 34, 52, 0x5f95a8)
				for k := 0; k < 28; k++ {
					b(u+29-k, 47+k, 4, 1, 0x9de6d9)
				}
				b(u+31-27*j, 63, 3, 23, frame)
				b(u+32-27*j, 64, 1, 21, brass)
			}
		} else {
			b(x+38, 12, 52, 7, frame)
			b(x+42, 19, 44, 55, 0x943552)
			b(x+45, 19, 38, 53, 0xd6455e)
			for k := 0; k < 22; k++ {
				b(x+42+k, 73, 44-k*2, 1+k/2, 0xd6455e)
			}
			b(x+48, 25, 32, 3, brass)
			for k := 0; k < 11; k++ {
				b(x+53+k, 40+k, 22-k*2, 2, brass)
			}
			b(x+59, 53, 11, 5, cream)
		}
	}
	// Brass girders of the glazed roof, hanging foliage and pendant lights.
	for i := 0; i < 10; i++ {
		x := i * 128
		for v := 0; v < 33; v++ {
			b(x+v*2, 32-v, 9, 2, frame)
			b(x+v*2, 32-v, 6, 1, brass)
			b(x+120-v*2, 32-v, 8, 2, frame)
			b(x+122-v*2, 32-v, 6, 1, brass)
		}
		for j := -3; j <= 3; j++ {
			u := x + j*5
			n := 3 + p.Intn(10)
			b(u, 0, 2, n*4, 0x225569)
			for k := 0; k < n; k++ {
				z := u - 3 + 4*(k%2)
				b(z, 4*k, 5, 5, 0x1d5260)
				b(z, 4*k, 4, 3, []int{0x318673, 0x55ad77, 0x87ce86}[p.Intn(3)])
			}
		}
		for _, u := range []int{x + 13, x + 115} {
			b(u, 0, 2, 45, frame)
			b(u-4, 44, 10, 15, frame)
			b(u-3, 46, 8, 11, 0xf7874b)
			b(u-2, 47, 5, 9, 0xffe6a3)
		}
	}
	b(0, 106, 1280, 5, frame)
	b(0, 108, 1280, 1, brass)
	// Pool of sunlight with shadows from the skylight bars.
	for y := 118; y < 810; y++ {
		for x := 0; x < 1280; x++ {
			u := (x + y/2 + 68) % 448
			v := (y + 12) % 124
			f := .29
			if u > 346 || u%88 < 7 || v < 8 {
				f = .045
			}
			if y > 655 {
				f *= float64(816-y) / 161
			}
			old := p.RGBAAt(x, y)
			c := int(old.R)<<16 | int(old.G)<<8 | int(old.B)
			p.SetRGBA(x, y, pigment(blendRGB(c, 0xfff0c3, f)))
		}
	}
	for _, x := range []int{0, 1255} {
		b(x, 0, 25, 816, frame)
		b(x+2, 0, 21, 816, deep)
		b(x+6, 0, 3, 816, brass)
	}
	b(0, 747, 1280, 69, frame)
	for x := 0; x < 1280; x += 48 {
		b(x, 757, 46, 59, deep)
		b(x+3, 763, 40, 44, 0x674e77)
		b(x+5, 766, 36, 3, 0xa26b76)
	}
	b(0, 752, 1280, 3, brass)
	return p.RGBA
}

func (r *Renderer) atrium(d *ebiten.Image, x, y float32) {
	if r.hall == nil {
		r.hall = ebiten.NewImageFromImage(paintAtrium())
		for i, name := range []string{"BIBLIOTECA", "UNIVERSITÀ", "PALESTRA"} {
			u := float32(192 + 384*i)
			drawRunPanel(r.hall, game.Rect{X: u - 53, Y: 33, W: 106, H: 21}, runInk, runGold)
			r.drawRunCentered(r.hall, name, u, 36, runCream)
		}
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-math.Round(float64(x)), -math.Round(float64(y))-56)
	d.DrawImage(r.hall, op)
	if r.Calm {
		return
	}
	for i := 0; i < 48; i++ {
		u := float32(i*149%1280) - x + float32(math.Sin(float64(r.tick)+float64(i))*8)
		v := float32(math.Mod(float64(i*105)+float64(r.tick)*8, 720)) - y
		vector.DrawFilledRect(d, u, v, 2, 2, PremulColor(runCream, 156), false)
	}
}

func (r *Renderer) campusProp(d *ebiten.Image, p *game.MapProp, cx, cy float32) {
	x, y := snapPixel(p.X-cx), snapPixel(p.Y-cy)
	w, h := p.W, p.H
	b := func(a, z, u, v float32, c int) { vector.DrawFilledRect(d, x+a, y+z, u, v, pigment(c), false) }
	const dk = 0x432940
	const edge = 0x74435b
	const light = 0xffdb9e
	const wood = 0xb05651
	const paper = 0xfff4cd
	for j := float32(0); j < 9; j++ {
		vector.DrawFilledRect(d, x-j*2, y+h-5+j, w, 1, Premul(62, 30, 68, 76), false)
	}
	switch p.Kind {
	case game.CampusPillar:
		b(0, 58, 40, 18, dk)
		b(2, 59, 36, 14, edge)
		b(3, 59, 34, 5, light)
		b(6, 9, 28, 51, dk)
		b(8, 10, 24, 49, 0xd58473)
		b(10, 11, 16, 47, 0xf4b47e)
		for i := float32(0); i < 3; i++ {
			b(11+6*i, 17, 3, 36, 0xb97169)
			b(12+6*i, 17, 2, 36, light)
		}
		b(4, 51, 32, 6, edge)
		b(6, 52, 29, 2, light)
		b(0, 0, 40, 15, dk)
		b(2, 2, 36, 11, wood)
		b(2, 3, 36, 4, light)
		b(4, 8, 32, 3, 0x813855)
		for j := float32(0); j < 4; j++ {
			u := 3 + j*9
			height := 2 + int(j*7)%4
			for k := 0; k < height; k++ {
				z := u + float32(k%2)*3
				v := float32(k*4 - 4)
				b(z, v, 6, 6, 0x204655)
				b(z+1, v, 4, 4, 0x339475)
				b(z+1, v, 3, 2, 0x8bd574)
			}
		}
		b(14, 9, 12, 8, dk)
		b(16, 10, 8, 5, 0xffb345)
		b(18, 11, 4, 2, paper)
	case game.CampusDesk:
		for _, u := range []float32{8, 68} {
			b(u, 0, 24, 46, dk)
			b(u+2, 2, 20, 42, 0x347880)
			b(u+3, 3, 17, 3, 0x8ebfa6)
			b(u+2, 35, 20, 3, 0x96dac1)
		}
		b(0, 9, w, 27, dk)
		b(2, 11, w-4, 22, wood)
		b(2, 11, w-4, 17, 0xe69b69)
		b(3, 12, w-6, 1, light)
		for _, u := range []float32{7, 55} {
			b(u, 15, 21, 12, edge)
			b(u+1, 14, 19, 11, paper)
			b(u+10, 14, 1, 11, 0xd6916f)
			for j := float32(0); j < 3; j++ {
				b(u+2, 16+j*3, 6, 1, 0x927c87)
				b(u+13, 16+j*3, 5, 1, 0x927c87)
			}
		}
		b(34, 17, 12, 8, 0x473e6b)
		b(34, 20, 12, 2, light)
		b(35, 13, 12, 6, 0xc12b54)
		b(83, 14, 15, 10, dk)
		b(84, 15, 13, 7, 0x5ccfc6)
		b(82, 24, 18, 2, 0x605577)
	case game.CampusSofa:
		b(3, 1, w-6, h-3, dk)
		b(5, 3, w-10, h-7, 0x783648)
		for i := float32(0); i < 3; i++ {
			u := 9 + 26*i
			b(u, 4, 24, 14, 0xd14454)
			b(u+1, 4, 22, 3, 0xff8865)
			b(u, 19, 24, 13, 0xff7461)
			b(u+1, 21, 22, 8, 0xf35154)
		}
		for _, u := range []float32{0, w - 10} {
			b(u, 14, 10, 22, dk)
			b(u+2, 16, 6, 17, 0xad344a)
			b(u+2, 16, 6, 5, 0xff9967)
		}
		b(15, 9, 16, 15, dk)
		b(16, 10, 14, 12, 0xffb24f)
		b(17, 11, 12, 2, light)
	case game.CampusBoard:
		b(4, 35, 6, 31, dk)
		b(w-10, 35, 6, 31, dk)
		b(0, 0, w, 55, dk)
		b(2, 2, w-4, 51, wood)
		b(4, 4, w-8, 47, 0x824154)
		b(6, 6, w-12, 43, 0x383052)
		text := "LIVE"
		a := 0xec476d
		if p.X > 640 {
			text = "VOLLEY"
			a = 0x327db1
		}
		b(9, 8, 46, 38, paper)
		b(10, 9, 44, 36, a)
		r.drawRunCentered(d, text, x+32, int(y+9), runCream)
		if p.X < 640 {
			for j := float32(0); j < 9; j++ {
				h := float32(4 + int(j*j*7)%14)
				if !r.Calm {
					h = 9 + float32(math.Sin(float64(r.tick*6+j*3))*6)
				}
				b(15+j*4, 42-h, 2, h, light)
			}
		} else {
			dy := float32(0)
			if !r.Calm {
				dy = float32(3 * math.Abs(math.Sin(float64(r.tick*3))))
			}
			campusBall(d, x+32, y+33-dy, 9)
		}
		for i := float32(0); i < 2; i++ {
			b(59, 10+19*i, 14, 15, paper)
			b(65, 10+19*i, 3, 3, wood)
			b(61, 15+19*i, 9, 1, edge)
			b(61, 18+19*i, 7, 1, edge)
		}
	case game.CampusPlant:
		b(5, 29, 19, 15, dk)
		b(7, 31, 15, 11, wood)
		b(8, 32, 4, 9, light)
		b(3, 27, 23, 6, dk)
		b(4, 28, 21, 3, light)
		for i := 0; i < 9; i++ {
			u, v := x+float32((i*i*11+i*7)%27), y+float32(4+i*10%21)
			vector.StrokeLine(d, x+14, y+29, u, v, 5, pigment(0x24414f), false)
			vector.DrawFilledCircle(d, u, v, 5, pigment(0x15505b), false)
			vector.DrawFilledCircle(d, u, v-2, 4, pigment([]int{0x24977a, 0x53c784, 0x88ce72}[i%3]), false)
			vector.DrawFilledRect(d, u-2, v-5, 3, 1, pigment(0xe4ee8f), false)
		}
	}
}

var campusMarks = [4][]string{
	{".......######", "...##########", "...##++++++##", "...##.....##.", "...##.....##.", "...##.....##.", "...##...####.", "...##..#####.", ".####..##+#-.", "#####...---..", "##+#-........", ".--.........."},
	{"....#####....", "..###...###..", ".##..#....##.", "##...##....##", "#.....#....-#", "#....##...--#", "#..##..#####-", "#.#....##..-#", "##...##....##", ".##.##....##.", "..###---###..", "....-----...."},
	{"..........##.", ".........#+##", "........##+#-", ".......####-.", "......####-..", ".....####-...", "....####-....", "...####-.....", "..####-......", ".#++#-.......", ".+++-........", ".#-.........."},
	{"..#########..", "..##++###.##.", ".....###...#.", ".....###.....", "....#####....", "...######-...", "...#+####-...", "...#+####-...", "...#+####-...", "...######-...", "...######-...", "....-----...."},
}

func (r *Renderer) campusShelter(d *ebiten.Image, x, y float32, k game.Archetype) {
	c := campusInk[k]
	for _, j := range []float32{-22, 18} {
		vector.DrawFilledRect(d, x+j, y-9, 5, 28, runInk, false)
		vector.DrawFilledRect(d, x+j+1, y-9, 2, 26, c, false)
	}
	slab(d, x-27, y-21, 54, 18, runInk)
	slab(d, x-25, y-19, 50, 14, runFace)
	emblem(d, campusMarks[k], x-6, y-19, 1, c)
	vector.DrawFilledRect(d, x-23, y+16, 46, 3, c, false)
}
func (r *Renderer) portalBus(d, img *ebiten.Image, b game.NeonBus, cx, y float32) {
	left, right := snapPixel(b.PortalIn-cx), snapPixel(b.PortalOut-cx)
	t := min(float32(1), (b.X-b.PortalIn+112)/58, (b.PortalOut+112-b.X)/58)
	if t <= 0 {
		return
	}
	for i, x := range []float32{left, right} {
		c := []color.RGBA{pigment(0x20fff0), pigment(0xff3f97)}[i]
		r.drawAdditiveGlow(d, x, y, 93, c, .65*t)
		for k := 0; k < 10; k++ {
			width := float32(19-k) * t
			vector.DrawFilledRect(d, x-width, y+41+float32(k*2), width*2, 2, PremulColor(c, uint8(103-10*k)), false)
		}
		for j := -45; j <= 45; j++ {
			m := float32(math.Sqrt(1-float64(j*j)/2116)) * t * 15
			v := y + float32(j)*t
			vector.DrawFilledRect(d, x-m-4, v, m*2+8, 2, runInk, false)
			vector.DrawFilledRect(d, x-m-2, v, m*2+4, 2, c, false)
			if m > 2 {
				vector.DrawFilledRect(d, x-m+2, v, m*2-4, 2, runFace, false)
			}
			if j%5 == 0 {
				vector.DrawFilledRect(d, x-m, v, m*2, 1, PremulColor(c, 128), false)
			}
		}
		if !r.Calm {
			for j := 0; j < 9; j++ {
				a := float64(j)*2.4 + float64(b.X)*.008
				u, v := x+float32(math.Cos(a))*25*t, y+float32(math.Sin(a))*48*t
				vector.DrawFilledRect(d, u-2, v, 5, 1, runCream, false)
				vector.DrawFilledRect(d, u, v-3, 1, 7, runCream, false)
			}
			for j := 0; j < 20; j++ {
				u := float32(math.Mod(float64(j*13)+float64(b.X)*.087, 57))
				v := float32(j*47%89-44) * t
				vector.DrawFilledRect(d, x+float32(1-i*2)*(u-26), y+v, float32(j%11+2), 2, c, false)
			}
		}
	}
	x := snapPixel(b.X - cx)
	if !r.Calm {
		for i := 0; i < 7; i++ {
			u := x - 64 - float32(i*23)
			if u < left || u > right {
				continue
			}
			a := float64(b.X)*.026 + float64(i*4)
			v := y + 11 + float32(math.Sin(a)*22)
			vector.StrokeLine(d, u, v, u+float32(8*math.Cos(a)), v+float32(5*math.Sin(a)), 4, runCream, false)
			vector.StrokeLine(d, u, v, u+float32(5*math.Cos(a)), v+float32(3*math.Sin(a)), 1, runSky, false)
		}
	}
	w := float32(img.Bounds().Dx())
	// Clip the moving sprite at both apertures, even when either is off camera.
	lo, hi := max(0, int(left-x+w/2)), min(int(w), int(right-x+w/2))
	if lo < hi {
		area := img.Bounds()
		area.Max.X = area.Min.X + hi
		area.Min.X += lo
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(x-w/2)+float64(lo), float64(y)-float64(area.Dy())/2)
		d.DrawImage(img.SubImage(area).(*ebiten.Image), op)
		// Replace the city route digit only while the whole display is visible.
		if lo <= 79 && hi >= 84 {
			u, v := x-w/2+80, y-13
			vector.DrawFilledRect(d, u-1, v, 5, 5, runInk, false)
			for _, z := range []float32{0, 2, 4} {
				vector.DrawFilledRect(d, u, v+z, 3, 1, runGold, false)
			}
			vector.DrawFilledRect(d, u+2, v+1, 1, 1, runGold, false)
			vector.DrawFilledRect(d, u, v+3, 1, 1, runGold, false)
		}
	}
}

// DrawCampusArrival keeps the title readable over the windows and bulletin boards.
func (r *Renderer) DrawCampusArrival(d *ebiten.Image) {
	b := game.Rect{X: 21, Y: 263, W: 235, H: 69}
	drawRunPanel(d, b, runInk, runGold)
	vector.DrawFilledRect(d, 26, 268, 3, 59, runCoral, false)
	r.drawScaledText(d, "UNIVERSITÀ", 38, 267, 2, runCream, runInk)
	r.drawTextColored(d, "LINEA 02   /   PREMI PER SALTARE", 39, 304, runGold)
	for i, c := range campusInk {
		emblem(d, campusMarks[i], 176+float32(i)*17, 277, 1, c)
	}
}

// Layer below characters and all hazards. Use the arena clock so cues suspend with trials.
func (r *Renderer) campusLife(d *ebiten.Image, w *game.World, cx, cy float32) {
	clock := float64(w.RunTime)
	if r.Calm {
		clock = 0
	}
	if !r.Calm {
		// Moving soft shadows under the glazed roof.
		for i := 0; i < 4; i++ {
			u := float32(i*412) - cx + float32(math.Sin(clock*.14+float64(i))*90)
			for k := 0; k < 6; k++ {
				x := u + float32(k*11)
				vector.StrokeLine(d, x+150, 40-cy, x-210, 718-cy, 108-float32(k)*11, Premul(53, 42, 99, 5), false)
			}
		}
	}
	for i := 0; i < 3; i++ {
		wx := float32(192 + 384*i)
		x, y := wx-cx, -cy
		if x < -60 || x > 700 || y < -54 {
			continue
		}
		open := float32(0)
		for _, p := range w.Police.Officers {
			if p.Active {
				open = max(open, clampF((115-absf(p.X-wx)-absf(p.Y-44))/70, 0, 1))
			}
		}
		if w.DistrictEvent.Active == game.DistrictEventZTLJam {
			open = max(open, min(1, w.DistrictEvent.Timer*2, (w.DistrictEvent.Duration-w.DistrictEvent.Timer)*2))
		}
		if open <= 0 {
			continue
		}
		gap := snapPixel(open * 29)
		vector.DrawFilledRect(d, x-38, y-2, 76, 51, runInk, false)
		for _, side := range []float32{-1, 1} {
			b := x + side*gap
			s := b
			if side < 0 {
				s = x - 38
			}
			vector.DrawFilledRect(d, s, y-2, 38-gap, 51, pigment(0x548593), false)
			vector.DrawFilledRect(d, s, y+32, 38-gap, 16, pigment(0x504368), false)
			vector.DrawFilledRect(d, b-1, y, 3, 49, runGold, false)
			vector.DrawFilledRect(d, b+side*4, y+9, 2, 18, runInk, false)
		}
		vector.DrawFilledRect(d, x-gap, y+46, 2*gap, 3, runTeal, false)
	}
	for _, s := range w.Stamps {
		x, y := s.X-cx, s.Y-cy
		if x < -18 || y < -22 || x > 660 || y > 380 {
			continue
		}
		if s.Found {
			vector.StrokeCircle(d, x, y, 10, 2, PremulColor(runInk, 152), false)
			vector.StrokeLine(d, x-5, y, x-1, y+4, 2, runInk, false)
			vector.StrokeLine(d, x-1, y+4, x+5, y-4, 2, runInk, false)
			continue
		}
		slab(d, x-11, y+10, 23, 4, PremulColor(runInk, 88))
		y -= float32(2 * math.Sin(clock*3+float64(x+cx)))
		slab(d, x-10, y-14, 21, 26, runInk)
		slab(d, x-8, y-12, 17, 22, runCream)
		vector.DrawFilledRect(d, x-7, y-11, 3, 20, runCoral, false)
		vector.DrawFilledRect(d, x-2, y-9, 9, 2, pigment(0xaa5c59), false)
		vector.DrawFilledRect(d, x-2, y-5, 6, 1, pigment(0xaa5c59), false)
		drawStarIcon(d, x+2, y+3, 5, pigment(0xbd485b))
		drawStarIcon(d, x+10, y-12, 4, runGold)
	}
	if w.Encore > 0 && !r.Calm {
		f := 1 - w.Encore/1.5
		for i := 0; i < 9; i++ {
			a := float64(i)*.698 + float64(f)
			x := w.Player.X - cx + float32(math.Cos(a))*(32+f*128)
			y := w.Player.Y - cy + float32(math.Sin(a))*(29+f*90)
			emblem(d, campusMarks[0], x-6, y-6, 1, PremulColor(runLilac, uint8((1-f)*220)))
		}
	}
	for _, s := range w.Shops {
		x, y := s.X-cx, s.Y-cy
		if x < 0 || x > 640 || y < 0 || y > 360 {
			continue
		}
		if !r.Calm {
			r.drawAdditiveGlow(d, x, y-10, 23, runGold, .14+.05*float32(math.Sin(clock*2.7)))
		}
	}
}
