package main

var campus = []look{
	{"chitarra", 0xcf355b, 0x652047, 0xff8167, 0xffdf8e, 0x37214b, 0x241439, 0xff3170},
	{"volley", 0x572a49, 0x30193d, 0xb35e56, 0xffb76a, 0x188cc5, 0x204589, 0xfff693},
	{"docente", 0x326172, 0x212f50, 0x54a59c, 0xa9ffcd, 0xde564e, 0x92334b, 0xffde98},
	{"bidello", 0x868498, 0x4b465f, 0xbcb2a7, 0xffebce, 0x138f94, 0x225673, 0xfdd151},
}

func (c pen) accessory(l look, bob int) {
	switch l.name {
	case "chitarra":
		c.line(-6, 6, -3, 9, 2, white)
		c.b(-10, 16, 2, 5, gold)
		c.line(-8, 24, 1, 29, 2, l.accent)
		c.o(-4, 28, 6, 4, ink)
		c.o(-4, 28, 5, 3, 0xe72166)
		c.o(0, 26, 4, 3, ink)
		c.o(0, 26, 3, 2, 0xff6791)
		c.line(-3, 28, 12, 19, 3, ink)
		c.line(-3, 28, 12, 19, 1, aqua)
		c.line(12, 19, 14, 17, 2, gold)
		c.b(6, 23, 3, 2, skin)
		c.b(-5, 27, 3, 2, white)
	case "volley":
		c.b(-9, 8, 19, 4, 0x16568a)
		c.b(-9, 8, 18, 2, white)
		c.b(-8, 10, 17, 1, 0x4ecfff)
		c.b(-5, 22, 10, 6, l.coat)
		c.b(-1, 23, 4, 1, white)
		c.line(2, 24, 0, 27, 1, white)
		c.o(-8, 25, 5, 5, ink)
		c.o(-8, 25, 4, 4, white)
		c.line(-11, 23, -7, 26, 2, gold)
		c.b(-7, 22, 2, 4, 0x3498d8)
		c.b(-10, 27, 5, 2, 0x3498d8)
		c.b(-11, 26, 3, 1, white)
	case "docente":
		for _, x := range []int{-3, 5} {
			c.b(x-3, 13, 7, 1, 0x6a183c)
			c.b(x-2, 18, 5, 1, 0x6a183c)
			c.b(x-3, 14, 1, 4, 0x6a183c)
			c.b(x+3, 14, 1, 4, 0x6a183c)
			c.b(x-2, 14, 1, 2, white)
		}
		c.b(0, 14, 3, 1, 0x6a183c)
		c.line(-10, 10, -4, 6, 1, gold)
		c.b(-7, 23, 10, 8, ink)
		c.b(-6, 24, 8, 6, 0xffe7b6)
		c.b(-6, 24, 1, 6, 0xef4560)
		c.b(-3, 25, 4, 1, 0x865079)
		c.b(-7, 27, 3, 2, skin)
		c.line(6, 26, 12, 19, 2, ink)
		c.line(7, 26, 13, 19, 1, 0xff5338)
	case "bidello":
		c.o(0, 7, 10, 5, ink)
		c.o(0, 7, 9, 4, l.coat)
		c.b(-9, 8, 20, 3, l.fold)
		c.b(-2, 9, 15, 2, l.accent)
		c.b(1, 5, 4, 2, white)
		c.o(-1, 19, 3, 1, l.low)
		c.o(4, 19, 3, 1, l.low)
		c.b(0, 22, 2, 7, l.fold)
		c.b(-4, 24, 3, 2, l.accent)
		c.b(4, 27, 7, 5, gold)
		c.b(4, 27, 5, 2, white)
		c.b(-12, 23, 7, 9, ink)
		c.b(-11, 24, 5, 7, aqua)
		c.b(-10, 25, 1, 4, white)
		c.b(-10, 21, 3, 3, l.fold)
		c.b(-11, 20, 8, 2, gold)
		c.b(-7, 27, 3, 2, skin)
	}
}
