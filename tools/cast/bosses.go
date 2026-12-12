package main

import "image"

const bossSize = 48

var bosses = []look{
	{"amica", 0xe63581, 0x84235f, 0xff85b0, 0xffefbf, 0xdf296b, 0x66254f, 0xfff26a},
	{"amante", 0xc6234d, 0x6d153a, 0xff5961, 0xffb49b, 0x382038, 0x1d152e, 0xff3470},
	{"prof", 0x4292ac, 0x244268, 0x97e3dd, white, 0x244976, 0x172b50, 0x7affea},
	{"dirigente", 0x382a52, 0x1d1730, 0x745a85, 0xf79384, 0xebac46, 0x993c36, 0xffed91},
	{"rettrice", 0x8641bf, 0x4c236b, 0xd193ed, 0xffe6ef, 0x482561, 0x241633, 0xffc457},
	{"mamma", 0xae4431, 0x642433, 0xf68242, 0xffc685, 0xf3544e, 0x94253f, 0xffe0b0},
}

// Accessories use the hand's pivot. Frame 3 raises them during the attack.
func bossFrame(l look, i int) *image.RGBA {
	src := image.NewRGBA(image.Rect(0, 0, bossSize, bossSize))
	c := pen{src, 23, 6}
	bob := []int{0, 1, 0, -1}[i]
	h := c.at(0, bob)
	swing := 0
	if i == 3 {
		swing = -4
	}
	switch l.name {
	case "amica":
		for _, s := range []int{-1, 1} {
			h.locks(l, s*11, 7, 6, 6)
			h.locks(l, s*13, 15+bob, 5, 7)
			h.locks(l, s*15, 21+bob, 4, 5)
			h.b(s*11-3, 10, 7, 2, l.accent)
		}
	case "amante":
		h.locks(l, -7, 17, 9, 13)
		h.locks(l, -12, 24+bob, 7, 7)
		h.locks(l, 9, 17, 5, 11)
	case "prof":
		h.locks(l, -8, 5, 7, 7)
		h.line(-14, 1, -7, 7, 1, gold)
		h.locks(l, 0, 13, 12, 10)
	case "dirigente":
		h.b(-12, 10, 24, 12, l.low)
		h.locks(l, -4, 12, 9, 11)
		h.locks(l, 8, 13, 5, 9)
	case "rettrice":
		h.locks(l, 0, 16, 13, 13)
		for _, s := range []int{-1, 1} {
			h.locks(l, s*10, 20, 5, 11)
			h.locks(l, s*14, 28+bob, 5, 4)
		}
	case "mamma":
		for i := 0; i < 5; i++ {
			h.locks(l, i*5-10, 7+(i-2)*(i-2), 6, 7)
		}
		for _, s := range []int{-1, 1} {
			h.locks(l, s*11, 17, 6, 6)
			h.locks(l, s*9, 21, 5, 4)
		}
	}
	// Shoes, jacket and skirt.
	c.body(l, 0, bob, false, false)
	for k := 0; k < 4; k++ {
		w := 6 + k
		h.b(-w, 26+k*2, 2*w+2, 2, l.fold)
		h.b(-w+1, 26+k*2, w+2, 2, l.coat)
	}
	h.b(-8, 32, 18, 1, l.accent)
	h.b(-2, 22, 6, 6, white)
	h.b(0, 23, 2, 6, l.accent)
	h.b(-6, 28, 14, 2, ink)
	h.b(0, 28, 3, 2, gold)
	h.face(l, i == 2)
	// Eyebrows and earrings.
	if l.name != "mamma" && l.name != "amica" {
		h.line(-5, 12, -2, 13, 1, l.low)
		h.line(7, 12, 4, 13, 1, l.low)
	}
	h.b(-8, 19, 2, 2, l.accent)
	a := h.at(0, swing)
	switch l.name {
	case "amica":
		h.heart(8, 9, white)
		h.heart(-9, 8, l.accent)
		h.b(-1, 19, 4, 2, 0x9d1c48)
		h.b(-1, 19, 4, 1, white)
		h.heart(1, 24, l.coat)
		a.b(9, 17, 7, 12, ink)
		a.b(10, 18, 5, 9, 0x42c8d1)
		a.heart(12, 22, white)
	case "amante":
		h.locks(l, -5, 9, 6, 5)
		h.line(-8, 11, -4, 17, 2, l.hair)
		h.o(9, 10, 4, 4, 0x481934)
		h.heart(9, 10, l.gloss)
		h.b(1, 19, 3, 1, l.coat)
		h.b(4, 18, 1, 1, l.coat)
		h.b(-4, 22, 10, 1, ink)
		h.heart(1, 24, l.accent)
		a.line(10, 28, 16, 17, 2, 0x438263)
		a.o(16, 16, 4, 4, l.low)
		a.o(16, 15, 3, 3, l.hair)
		a.heart(16, 15, 0xff7992)
	case "prof":
		for _, x := range []int{-3, 5} {
			h.b(x-3, 13, 7, 1, ink)
			h.b(x-3, 18, 7, 1, ink)
			h.b(x-3, 14, 1, 4, ink)
			h.b(x+3, 14, 1, 4, ink)
			h.b(x-2, 14, 2, 1, white)
		}
		h.b(0, 15, 3, 1, ink)
		h.b(-11, 24, 9, 9, ink)
		h.b(-10, 25, 7, 7, 0xa42b51)
		h.b(-9, 25, 1, 7, gold)
		h.b(-7, 26, 3, 1, white)
		a.o(13, 24, 7, 7, ink)
		a.o(13, 24, 6, 6, l.accent)
		a.o(13, 24, 4, 4, l.fold)
		a.b(6, 24, 15, 2, white)
		a.b(6, 26, 15, 5, ink)
		a.b(7, 26, 13, 3, l.coat)
		for k := 0; k < 5; k++ {
			a.b(8+2*k, 24, 1, 1, ink)
		}
	case "dirigente":
		h.line(7, 5, -7, 12, 3, l.hair)
		h.line(3, 6, -6, 10, 1, l.gloss)
		for _, x := range []int{-3, 5} {
			h.b(x-3, 13, 7, 4, ink)
			h.b(x-2, 17, 5, 1, ink)
			h.b(x-3, 13, 7, 1, gold)
			h.line(x-2, 16, x, 14, 1, 0xaf8197)
		}
		h.b(0, 14, 3, 1, gold)
		h.b(0, 23, 2, 5, ink)
		a.b(11, 24, 6, 3, ink)
		a.b(12, 25, 4, 1, gold)
		a.b(7, 26, 14, 10, ink)
		a.b(8, 27, 12, 7, 0x724054)
		a.b(8, 27, 12, 3, 0xa85548)
		a.b(12, 29, 3, 2, gold)
	case "rettrice":
		for y := -3; y <= 5; y++ {
			width := 15 - 3*absInt(y-1)
			h.b(-width, y, 2*width+1, 1, l.fold)
		}
		h.line(-14, 2, 0, 6, 1, gold)
		h.line(0, 6, 14, 2, 1, gold)
		h.b(-10, 5, 20, 3, l.coat)
		h.b(-9, 7, 18, 1, l.accent)
		h.b(0, 0, 3, 2, gold)
		h.b(14, 2, 1, 10, gold)
		h.b(13, 11, 3, 4, gold)
		for _, s := range []int{-1, 1} {
			h.line(s*5, 22, 0, 28, 2, gold)
			h.line(s*5, 23, s*7, 33, 1, l.accent)
		}
		h.o(1, 27, 2, 2, white)
		h.b(0, 26, 3, 3, aqua)
		a.b(13, 18, 2, 20, 0xc77238)
		a.b(13, 18, 1, 19, gold)
		a.o(14, 18, 4, 4, l.accent)
		a.o(14, 18, 3, 3, ink)
		a.o(14, 18, 2, 2, aqua)
		a.b(13, 17, 1, 1, white)
	case "mamma":
		h.b(-10, 8, 20, 2, l.coat)
		h.b(-8, 8, 3, 1, white)
		h.heart(-9, 8, white)
		h.b(-4, 24, 10, 9, white)
		h.heart(1, 28, l.coat)
		a.line(10, 25, 15, 16, 5, ink)
		a.o(17, 17, 4, 5, l.fold)
		a.o(17, 16, 3, 4, 0xffa4aa)
		a.line(12, 26, 16, 18, 3, l.coat)
		a.line(13, 18, 18, 20, 2, white)
	}
	a.b(8, 24, 4, 4, ink)
	a.b(8, 24, 3, 3, skin)
	if swing != 0 {
		h.line(6, 24, 9, 20, 2, l.coat)
	}
	return outline(src)
}
func absInt(x int) int { return max(-x, x) }
