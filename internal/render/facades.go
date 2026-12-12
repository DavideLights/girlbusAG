package render

import "girlbusAG/internal/game"

// Upper storeys share the shop's existing 96px frontage. The lower edge
// meets the ground-floor sign, leaving the pavement and collision data alone.
func (p streetPainter) upperFloor(x int, k game.PropKind, base int) {
	const sea = 0x5fefdf
	const indigo = 0x342c54
	const plum = 0x592f5b
	const peach = 0xff936a
	const coral = 0xea4b57
	const stone = 0xffc694
	const paper = 0xfff0ce
	const mauve = 0x9463a3
	b := func(a, y, w, h, c int) { p.box(x+a, y, w, h, c) }
	o := func(a, y, w, h, c int) { p.oval(x+a, y, w, h, c) }
	cornice := func(y, w, c int) {
		b(48-w, y, w*2, 5, iron)
		b(48-w, y, w*2, 1, c)
		b(50-w, y+2, w*2-4, 1, blendRGB(c, iron, .45))
	}
	window := func(u, y, w, h, c int) {
		b(u-2, y-2, w+4, h+4, iron)
		for j := 0; j < h; j++ {
			b(u, y+j, w, 1, blendRGB(c, plum, .78*float64(j)/float64(h)))
		}
		b(u+1, y+1, 2, h-2, blendRGB(c, paper, .4))
		b(u+w/2-1, y, 2, h, iron)
		b(u, y+h/2, w, 2, iron)
		b(u-3, y+h+1, w+6, 2, stone)
	}
	switch k {
	case game.PropBuildingKonbini:
		p.balcony(x, 7, base)
		// Laundry across the upper floor.
		for i := 0; i < 80; i++ {
			b(i+8, 27+i*(80-i)/300, 1, 1, iron)
		}
		for i, c := range []int{paper, sea, coral, stone} {
			u := 16 + i*18
			y := 27 + (u-8)*(88-u)/300
			b(u, y, 11, 12, trim)
			b(u, y, 10, 11, c)
			b(u-2, y+1, 14, 4, c)
			b(u+1, y-1, 1, 3, sun)
			b(u+8, y-1, 1, 3, sun)
			b(u, y+8, 10, 1, blendRGB(c, trim, .4))
		}
	case game.PropBuildingPizzeria, game.PropBuildingCoffee:
		c := 0xde8061
		if k == game.PropBuildingCoffee {
			c = 0x589385
		}
		b(0, 0, 96, 60, c)
		for row := 0; row < 11; row++ {
			for j := 0; j < 7; j++ {
				b(j*14+row%2*4, 5*row, 10, 1, blendRGB(c, iron, .18))
			}
		}
		for _, u := range []int{16, 48, 80} {
			o(u, 30, 13, 14, stone)
			o(u, 30, 11, 12, iron)
			o(u, 30, 9, 10, sun)
			b(u-13, 30, 27, 25, stone)
			window(u-9, 30, 19, 21, peach)
			b(u-1, 19, 2, 12, iron)
			b(u-10, 27, 20, 2, iron)
			p.flowers(x+u-11, 49, 22)
		}
		cornice(11, 51, stone)
		if k == game.PropBuildingCoffee {
			for i := 0; i < 12; i++ {
				c := []int{0x235562, 0x78ded1}[i%2]
				b(i*8, 18, 8, 11, c)
				o(i*8+4, 29, 4, 3, c)
			}
			// Ceramic cup hanging outside the cafe.
			b(82, 30, 1, 7, iron)
			o(82, 43, 11, 11, iron)
			o(82, 43, 10, 10, trim)
			o(87, 43, 3, 3, paper)
			o(87, 43, 2, 2, trim)
			b(77, 40, 9, 7, paper)
			b(78, 41, 7, 1, iron)
			b(76, 48, 12, 1, stone)
		} else {
			for i := 0; i < 14; i++ {
				b(i*7, 4, 6, 6, 0xc04d42)
				b(i*7, 4, 2, 6, peach)
			}
			for i, c := range []int{ivy, paper, coral} {
				b(41+5*i, 33, 5, 15, c)
			}
		}
	case game.PropBuildingArcade, game.PropBuildingVinylBar:
		a, c := sea, 0xf747a8
		if k == game.PropBuildingVinylBar {
			a, c = 0xff6782, 0xffd576
		}
		b(0, 0, 96, 60, indigo)
		for i := 0; i < 8; i++ {
			b(2+12*i, 0, 8, 60, plum)
			b(2+12*i, 3, 1, 57, mauve)
		}
		cornice(13, 49, c)
		for _, u := range []int{5, 75} {
			window(u, 23, 16, 30, mauve)
			for i := 0; i < 5; i++ {
				b(u+1, 26+i*6, 14, 1, a)
			}
		}
		o(48, 34, 25, 25, iron)
		o(48, 34, 23, 23, c)
		o(48, 34, 21, 21, plum)
		o(48, 34, 18, 18, indigo)
		if k == game.PropBuildingArcade {
			for _, u := range []int{37, 59} {
				o(u, 37, 6, 8, a)
				o(u, 37, 4, 6, indigo)
			}
			b(35, 26, 26, 14, a)
			b(34, 28, 28, 10, paper)
			b(35, 29, 26, 8, indigo)
			b(37, 32, 8, 2, a)
			b(40, 29, 2, 8, a)
			b(51, 33, 3, 3, c)
			b(56, 30, 3, 3, sun)
			b(47, 20, 2, 6, a)
			b(48, 20, 6, 2, a)
		} else {
			for i := 0; i < 4; i++ {
				o(48, 34, 19-3*i, 19-3*i, 0x71557e)
				o(48, 34, 18-3*i, 18-3*i, iron)
			}
			o(48, 34, 8, 8, a)
			o(48, 34, 4, 4, c)
			o(48, 34, 2, 2, iron)
			for i := 0; i < 11; i++ {
				b(32+i, 30-i, 3, 1, stone)
				b(54+i, 48-i, 2, 1, a)
			}
		}
		for _, u := range []int{1, 84} {
			for j := 0; j < 4; j++ {
				b(u+j*3, 56-j*2, 2, j*2+2, c)
			}
		}
	case game.PropBuildingMetro:
		b(0, 0, 96, 60, 0x4e6879)
		cornice(15, 50, sea)
		for i := 0; i < 5; i++ {
			window(4+i*18, 23, 16, 32, 0x8be4dd)
		}
		o(48, 33, 23, 23, iron)
		o(48, 33, 21, 21, 0xc17158)
		o(48, 33, 19, 19, sun)
		o(48, 33, 17, 17, paper)
		for _, j := range []int{-1, 1} {
			b(47, 32+j*14, 2, 3, iron)
			b(47+j*14, 32, 3, 2, iron)
			b(47+j*10, 22, 2, 2, trim)
			b(47+j*10, 43, 2, 2, trim)
		}
		b(47, 21, 2, 13, iron)
		b(47, 32, 11, 2, iron)
		o(48, 33, 2, 2, coral)
		cornice(55, 51, stone)
	case game.PropBuildingGelateria:
		b(0, 0, 96, 60, 0x935481)
		cornice(11, 49, sea)
		for i := 0; i < 6; i++ {
			window(4+i*15, 20, 12, 33, peach)
		}
		for i := 0; i < 12; i++ {
			c := []int{rose, paper}[i%2]
			b(i*8, 14, 8, 13, c)
			o(i*8+4, 26, 4, 4, c)
		}
		o(48, 35, 22, 22, trim)
		o(48, 35, 20, 20, sea)
		o(48, 35, 18, 18, plum)
		for i := 0; i < 16; i++ {
			b(40+i/2, 36+i, 16-i, 1, []int{sun, peach, stone}[i%3])
		}
		for i, c := range []int{sea, rose, cream} {
			u, y := 42+6*i, 32-i%2*8
			o(u, y, 7, 7, iron)
			o(u, y, 6, 6, c)
			b(u-3, y-4, 3, 2, paper)
		}
	case game.PropBuildingRamen:
		b(0, 0, 96, 60, 0x8d3c4d)
		for i := 0; i < 6; i++ {
			window(5+i*15, 24, 11, 30, sun)
		}
		for i := 0; i < 10; i++ {
			b(5-i, 10+i, 86+2*i, 1, []int{indigo, iron, mauve, indigo, iron}[i%5])
		}
		cornice(20, 52, coral)
		for _, u := range []int{11, 35, 60, 84} {
			b(u, 22, 1, 9, iron)
			o(u, 37, 8, 12, iron)
			o(u, 37, 7, 11, coral)
			o(u-1, 37, 5, 10, peach)
			for i := 0; i < 5; i++ {
				b(u-6, 31+i*3, 13, 1, 0xd94743)
			}
			b(u-4, 30, 2, 14, sun)
			b(u-3, 26, 7, 2, iron)
			b(u-3, 46, 7, 2, iron)
			b(u, 48, 1, 6, sun)
		}
	default:
		p.balcony(x, 7, base)
	}
}
