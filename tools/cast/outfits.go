package main

// Costumes reuse Alfredo's skeleton, face and timings. The two food hoods
// wrap around the face. The metal accessories move with the head.
var outfits = []look{
	{"drip", 0x382047, 0x23182c, 0x87487a, 0xff75cd, 0xcf3795, 0x512764, aqua},
	{"banana", 0x412034, 0x23182c, 0x884847, 0xffba57, 0xffdf35, 0xd78b12, 0xfff69b},
	{"chicken", 0x492637, 0x23182c, 0xa65239, 0xffbb4a, 0xe68c2b, 0x9b4422, 0xffcc66},
	{"samurai", 0x311935, 0x23182c, 0x794659, 0xff7c65, 0xaf1f40, 0x321f40, gold},
}

func (l look) player() bool {
	switch l.name {
	case "alfredo", "drip", "banana", "chicken", "samurai":
		return true
	}
	return false
}

func (c pen) costume(l look, lean, bob int) {
	h := c.at(lean, bob)
	t := c.at(0, bob)
	switch l.name {
	case "drip":
		for _, x := range []int{-10, 8} {
			h.b(x, 13, 3, 6, ink)
			h.b(x, 14, 2, 4, 0xff35af)
			h.b(x, 15, 1, 2, white)
		}
		h.b(-8, 13, 18, 4, ink)
		h.b(-5, 17, 5, 2, ink)
		h.b(3, 17, 5, 2, ink)
		h.b(-6, 14, 15, 2, aqua)
		h.b(-5, 16, 5, 1, 0x2386ca)
		h.b(3, 16, 5, 1, 0x2386ca)
		for _, x := range []int{-4, -1, 5} {
			h.line(x, 16, x+2, 14, 1, white)
		}
		t.line(-4, 22, 0, 26, 2, 0xff70ba)
		t.line(0, 26, 4, 22, 2, aqua)
		t.b(-4, 28, 10, 1, aqua)
	case "banana", "chicken":
		// Build a cut-out hood by preserving the pixels inside its opening.
		for y := 2; y <= 26; y++ {
			for x := -13; x <= 12; x++ {
				if x*x*100+(y-15)*(y-15)*144 < 9100 {
					continue
				}
				xx := x
				if y < 11 && l.name == "banana" {
					xx += (11 - y) * 2 / 3
				}
				width := []int{0, 0, 4, 6, 7, 8, 9, 10, 11, 11, 12, 12, 12, 12, 12, 12, 12, 12, 12, 12, 12, 11, 10, 9, 8, 7, 6}[y]
				if xx < -width || xx > width {
					continue
				}
				col := l.coat
				if xx > width-4 || y > 23 {
					col = l.fold
				} else if xx < -width+4 || y < 5 {
					col = l.accent
				}
				h.b(x, y, 1, 1, col)
			}
		}
		if l.name == "banana" {
			h.line(-10, 2, -6, 5, 3, 0x894327)
			h.b(-10, 2, 4, 1, ink)
			h.line(2, 4, 6, 7, 1, 0xfff598)
			h.b(-10, 19, 1, 3, white)
			t.b(-3, 25, 8, 4, l.coat)
			t.b(-2, 25, 2, 4, l.accent)
			t.b(2, 26, 3, 2, 0x2b77bb)
			t.b(3, 26, 1, 1, white)
		} else {
			h.line(6, 7, 10, 4, 3, ink)
			h.line(7, 7, 10, 4, 2, white)
			h.o(9, 4, 2, 2, white)
			h.o(11, 6, 2, 2, white)
			h.b(11, 7, 2, 1, 0xe1bda0)
			for _, a := range [][2]int{{-7, 6}, {-4, 4}, {1, 6}, {-11, 13}, {9, 10}, {-7, 22}, {6, 23}} {
				h.b(a[0], a[1], 3, 2, 0xb95c28)
				h.b(a[0], a[1], 2, 1, 0xffdd88)
			}
			t.b(-3, 25, 9, 4, l.coat)
			t.b(1, 27, 3, 1, l.fold)
		}
	case "samurai":
		for _, s := range []int{-1, 1} {
			for i := 0; i < 3; i++ {
				h.b(s*(8+i)-2, 11+i*3, 5, 3, ink)
				h.b(s*(8+i)-2, 11+i*3, 5, 1, l.coat)
			}
			t.b(s*7-3, 22, 7, 3, ink)
			t.b(s*7-3, 22, 7, 1, gold)
			t.b(s*7-2, 23, 5, 1, l.coat)
		}
		h.o(0, 9, 10, 7, black)
		h.b(-10, 10, 21, 2, ink)
		h.b(-9, 9, 19, 1, 0xe94145)
		for _, s := range []int{-1, 1} {
			h.line(0, 8, s*8, 5, 2, gold)
			h.line(s*8, 5, s*10, 2, 2, gold)
			h.line(s*2, 8, s*8, 5, 1, 0xfff7a8)
		}
		h.b(-1, 6, 4, 4, 0xf43e4f)
		h.b(0, 6, 2, 2, white)
		h.b(-6, 14, 15, 5, ink)
		h.line(-5, 14, -1, 16, 1, aqua)
		h.line(7, 14, 3, 16, 1, aqua)
		h.b(-4, 18, 11, 3, black)
		h.b(-1, 19, 5, 1, l.coat)
		for i := 0; i < 3; i++ {
			t.b(-4, 24+i*2, 10, 2, black)
			t.b(-3, 24+i*2, 8, 1, l.coat)
		}
		t.b(0, 25, 2, 2, gold)
	}
}
