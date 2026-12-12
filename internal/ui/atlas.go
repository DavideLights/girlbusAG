package ui

import (
	"image"
	"image/draw"
	"math"
	"math/rand"

	"girlbusAG/internal/game"
)

// The atlas is a static pixel painting. It has its own random stream and
// is baked once, so opening the timetable never advances a run.
type atlasPaper struct{ *image.RGBA }

func (a atlasPaper) box(x, y, w, h, ink int) {
	draw.Draw(a.RGBA, image.Rect(x, y, x+w, y+h), image.NewUniform(dusk(ink)), image.Point{}, draw.Src)
}
func (a atlasPaper) disc(x, y, r, ink int) {
	for dy := -r; dy <= r; dy++ {
		dx := int(math.Sqrt(float64(r*r - dy*dy)))
		a.box(x-dx, y+dy, 1+2*dx, 1, ink)
	}
}
func (a atlasPaper) path(width, ink int, pts ...int) {
	for i := 2; i < len(pts); i += 2 {
		x, y := pts[i-2], pts[i-1]
		dx, dy := pts[i]-x, pts[i+1]-y
		n := max(1, int(math.Hypot(float64(dx), float64(dy))))
		for j := 0; j <= n; j++ {
			a.disc(x+j*dx/n, y+j*dy/n, width, ink)
		}
	}
}
func (a atlasPaper) pine(x, y, n int) {
	a.box(x-3, y, 10, 2, 0x829e77)
	a.box(x-1, y-4, 2, 6, 0x795061)
	for i := 0; i < n; i++ {
		w := i / 2
		a.box(x-w, y-n+i-1, w+1, 1, 0x317569)
		a.box(x+1, y-n+i-1, w, 1, 0x235562)
		if i < n/2 {
			a.box(x-w, y-n+i-1, 1, 1, 0xb5cd7a)
		}
	}
}
func (a atlasPaper) tower(x, y, w, h, roof int) {
	const ink = 0x513952
	a.box(x+2, y-2, w+5, 4, 0xae8569)
	a.box(x, y-h, w, h+1, ink)
	a.box(x+1, y-h+1, w-2, h-2, 0xffddb1)
	a.box(x+w*2/3, y-h+1, w/3-1, h-2, 0xc28381)
	for i := y - h + 4; i <= y-5; i += 5 {
		for j := x + 2; j <= x+w-4; j += 4 {
			a.box(j, i, 2, 3, 0x6a5372)
		}
	}
	a.box(x-1, y-h-2, w+2, 5, ink)
	a.box(x, y-h-1, w, 3, roof)
	a.box(x+1, y-h-1, w-3, 1, 0xffce98)
	a.box(x+w/2-1, y-5, 3, 5, ink)
}
func (a atlasPaper) palm(x, y int) {
	a.path(1, 0x784353, x, y, x+2, y-9, x, y-17)
	for _, s := range []int{-1, 1} {
		a.path(2, 0x277968, x, y-16, x+s*7, y-20, x+s*12, y-17)
		a.path(1, 0x559952, x, y-16, x+s*5, y-15, x+s*9, y-10)
		a.path(1, 0x398468, x, y-16, x+s*3, y-23)
	}
	a.box(x-2, y-17, 4, 3, 0x875052)
}

func coast(x int) int {
	v := float64(x)
	return int(280 + 12*math.Sin(v*.035) + 5*math.Sin(v*.087) - .00145*(v-183)*(v-183))
}
func paintAtlas() *image.RGBA {
	a := atlasPaper{image.NewRGBA(image.Rect(0, 0, game.ScreenWidth, game.ScreenHeight))}
	g := rand.New(rand.NewSource(27))
	for x := 0; x < 640; x++ {
		shore := coast(x)
		for y := 0; y < 360; y++ {
			h := .82*math.Sin(float64(x)/40+.65) + math.Cos(float64(y)/23) + .37*math.Sin(float64(x+y)/13)
			ink := 0xf1d596
			switch {
			case y > shore+20:
				ink = 0x428c9a
			case y > shore+9:
				ink = 0x56a7ac
			case y > shore+3:
				ink = 0x7dc7ba
			case y > shore:
				ink = 0xfff1bc
			case y > shore-13:
				ink = 0xf5c584
			case h > 1.5 || y < 63:
				ink = 0x96b079
			case h > .87:
				ink = 0xb6c382
			case h > .27:
				ink = 0xd4cd89
			case h < -1.32:
				ink = 0xecc88a
			}
			c := dusk(ink)
			grain := g.Intn(10) - 5
			if x%50 == 0 || y%50 == 0 {
				grain -= 9
			}
			if x%133 < 2 {
				grain -= 16
			} else if x%133 < 5 {
				grain += 9
			}
			c.R = uint8(max(0, min(255, int(c.R)+grain)))
			c.G = uint8(int(c.G) + grain)
			c.B = uint8(int(c.B) + grain)
			a.SetRGBA(x, y, c)
		}
	}
	for i := 0; i < 190; i++ {
		x, y := g.Intn(402), g.Intn(90)+228
		if y > coast(x)+5 {
			a.box(x, y, 3+g.Intn(9), 1, 0x9bd5c3)
		}
	}
	for i := 0; i < 140; i++ {
		x, y := g.Intn(412), g.Intn(188)+58
		if y < coast(x)-17 {
			a.box(x, y, 1+g.Intn(5), 1, 0xcead73)
		}
	}
	river := []int{178, 29, 183, 70, 170, 91, 178, 118, 207, 149, 207, 171, 182, 196, 162, 200, 146, 224, 151, 257, 178, 284}
	for _, pen := range [][2]int{{8, 0xffedb5}, {6, 0x659ea1}, {4, 0x89c7b5}} {
		a.path(pen[0], pen[1], river...)
	}
	// A grid of warm blocks, then the main roads and bridge decks.
	for row := 0; row < 6; row++ {
		for col := 0; col < 9; col++ {
			x, y := col*17-4, 88+row*18
			if (row == 0 || col == 8) && g.Intn(2) == 0 {
				continue
			}
			a.box(x, y, 15, 16, 0xffe6ab)
			a.box(x+2, y+2, 11, 12, 0xeab07f)
			a.box(x+3, y+3, 4, 7, 0xf6cb96)
		}
	}
	for _, road := range [][]int{
		{-5, 106, 52, 106, 94, 152, 138, 152, 166, 135, 222, 135, 287, 100, 354, 100, 415, 130},
		{-3, 231, 51, 231, 91, 193, 142, 193, 166, 181, 253, 181, 287, 202, 362, 202, 403, 168},
		{34, 260, 32, 175, 69, 137, 69, 93, 119, 51, 129, 24},
		{225, 37, 223, 99, 249, 127, 249, 210, 217, 248, 184, 257, 96, 257},
		{292, 34, 292, 146, 322, 181, 320, 245},
		{301, 222, 259, 245, 210, 250, 195, 264},
	} {
		a.path(3, 0xc29976, road...)
		a.path(2, 0xffedbb, road...)
	}
	for _, pt := range [][2]int{{194, 135}, {202, 181}} {
		x, y := pt[0], pt[1]
		a.box(x-10, y-4, 21, 9, 0x85546a)
		a.box(x-10, y-2, 21, 5, 0xf8c77f)
		for i := -10; i <= 10; i += 4 {
			a.box(x+i, y-5, 2, 2, 0x603953)
			a.box(x+i, y+3, 2, 2, 0x603953)
		}
	}
	for _, p := range [][3]int{{33, 71, 26}, {70, 73, 18}, {144, 55, 17}, {343, 63, 25}, {375, 92, 17}, {239, 152, 11}, {362, 168, 17}, {110, 219, 16}, {20, 208, 15}, {199, 228, 14}, {269, 213, 10}} {
		for i := 0; i < p[2]; i++ {
			a.pine(p[0]+g.Intn(52)-26, p[1]+g.Intn(28)-14, 6+g.Intn(8))
		}
	}
	// Old town roofline, tram garage, live venue and radio tower.
	for _, b := range [][4]int{{61, 132, 15, 31}, {78, 130, 13, 45}, {100, 129, 18, 53}, {119, 133, 16, 33}, {52, 146, 17, 22}, {132, 141, 11, 25}, {235, 95, 14, 22}, {255, 83, 12, 24}, {310, 87, 15, 29}, {327, 93, 11, 22}, {21, 254, 21, 13}, {42, 254, 14, 21}} {
		a.tower(b[0], b[1], b[2], b[3], []int{0xbd4d53, 0x705179, 0xce6456}[g.Intn(3)])
	}
	a.box(107, 62, 2, 15, 0x573652)
	a.box(108, 62, 9, 5, 0xcb494e)
	// University pediment, clock, columns and front steps.
	a.box(285, 42, 2, 15, 0x563651)
	a.box(287, 42, 10, 5, 0xd9475b)
	a.box(262, 65, 48, 20, 0x543858)
	for i := 0; i < 15; i++ {
		a.box(285-2*i, 51+i, 2+i*4, 1, 0x4c3655)
		if i >= 3 {
			a.box(291-2*i, 51+i, i*4-10, 1, 0xde6655)
		}
	}
	a.disc(286, 60, 5, 0x683856)
	a.disc(286, 60, 3, 0xffe6a3)
	a.box(286, 58, 1, 3, 0x633054)
	a.box(286, 60, 2, 1, 0x633054)
	a.box(259, 65, 54, 3, 0xffc579)
	for j := 0; j < 6; j++ {
		x := 264 + j*8
		a.box(x, 68, 4, 14, 0xe68c66)
		a.box(x, 68, 2, 14, 0xffefb4)
		a.box(x-1, 68, 6, 2, 0xffebad)
	}
	a.box(261, 81, 50, 2, 0xffdb94)
	a.box(258, 83, 56, 2, 0xbe5958)
	for _, p := range [][2]int{{252, 265}, {273, 247}, {349, 243}, {381, 225}, {87, 258}} {
		a.palm(p[0], p[1])
	}
	for _, pt := range [][2]int{{286, 252}, {237, 266}, {370, 228}} {
		a.box(pt[0], pt[1], 2, 10, 0x6b4657)
		a.disc(pt[0], pt[1], 6, 0xdb5753)
		a.box(pt[0]-1, pt[1]-6, 3, 13, 0xffe7be)
	}
	for _, pt := range [][2]int{{117, 303}, {215, 308}, {376, 280}} {
		x, y := pt[0], pt[1]
		a.box(x-7, y, 15, 2, 0x613658)
		a.box(x-5, y+2, 11, 2, 0xf28967)
		for j := 1; j < 10; j++ {
			a.box(x-1, y-j-2, 1+j/2, 1, 0xffedbe)
		}
	}
	// Pier and a printed compass in the margin.
	a.box(306, 233, 14, 32, 0x714451)
	for y := 234; y < 264; y += 4 {
		a.box(307, y, 12, 3, 0xda8864)
		a.box(307, y, 12, 1, 0xffcb7a)
	}
	for _, x := range []int{304, 319} {
		a.box(x, 259, 3, 6, 0x533557)
	}
	a.disc(24, 118, 17, 0x72475a)
	a.disc(24, 118, 16, 0xffe6af)
	a.disc(24, 118, 13, 0xc79973)
	a.disc(24, 118, 12, 0xffe6af)
	for j := 0; j < 15; j++ {
		width := (15 - j) / 4
		a.box(24-width, 118-j, 1+2*width, 1, 0xb53547)
		a.box(24-width, 118+j, 1+2*width, 1, 0x473452)
		if j > 3 {
			a.box(24-j, 118-width, 1, width+1, 0x805061)
			a.box(24+j, 118, 1, width+1, 0x805061)
		}
	}
	a.disc(24, 118, 3, 0x573650)
	a.disc(24, 118, 1, 0xffda7e)
	return a.RGBA
}
