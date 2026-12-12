package main

import "image"

// Three-quarter view of the district shuttle, including its little route display.
// The side panel shares the wing motif of the paving at the centre of town.
func shuttle(golden bool) *image.RGBA {
	c := pen{image.NewRGBA(image.Rect(0, 0, 96, 48)), 0, 0}
	var (
		coral = 0xf05261
		wine  = 0x932950
		mint  = 0x64f1df
		blue  = 0x32335e
		dusk  = 0x845488
		light = 0xffcb81
	)
	if golden {
		coral, wine, mint, blue, dusk, light = 0xffbd30, 0x96402b, 0xffe682, 0x402640, 0x8b4664, 0xfff6c0
	}
	// Tyres visible below the chassis.
	for _, x := range []int{14, 59, 80} {
		c.o(x, 37, 6, 6, ink)
		c.o(x, 37, 4, 4, blue)
	}
	// Dark outer silhouette and stepped bonnet.
	c.b(2, 10, 89, 27, ink)
	c.b(4, 8, 84, 31, ink)
	c.b(7, 6, 78, 3, ink)
	c.b(10, 4, 71, 3, ink)
	c.b(90, 14, 2, 23, ink)
	c.b(92, 22, 2, 13, ink)
	c.b(3, 10, 65, 27, 0x54294e)
	c.b(4, 11, 63, 15, ink)
	c.b(4, 9, 65, 2, coral)
	c.b(6, 7, 80, 2, coral)
	c.b(10, 5, 71, 2, 0xff8670)
	c.b(7, 7, 61, 1, 0xffb881)
	c.b(15, 2, 15, 4, ink)
	c.b(16, 3, 13, 2, dusk)
	c.b(16, 3, 9, 1, light)
	c.b(37, 3, 19, 3, ink)
	c.b(38, 4, 17, 1, 0xf6a57d)
	// Sunset windows and passengers.
	for i := 0; i < 5; i++ {
		x := 6 + i*10
		c.b(x, 13, 9, 11, blue)
		c.b(x, 14, 9, 6, dusk)
		c.b(x, 18, 9, 3, 0xe27583)
		c.b(x, 13, 9, 1, 0x936491)
		c.b(x, 15, 9, 1, blue)
		c.o(x+4, 20, 2, 2, 0x392340)
		c.o(x+4, 24, 4, 2, 0x392340)
		c.line(x+1, 19, x+4, 16, 1, 0xff9f96)
	}
	c.b(4, 25, 63, 2, mint)
	c.b(4, 27, 63, 1, 0x2285a1)
	c.b(4, 35, 63, 2, wine)
	c.b(4, 35, 63, 1, coral)
	c.b(4, 31, 3, 3, ink)
	c.b(4, 31, 2, 2, coral)
	if golden {
		c.b(4, 27, 63, 8, wine)
		for j := 0; j < 7; j++ {
			c.b(7+j*8, 28, 5, 6, coral)
			c.b(7+j*8, 28, 5, 1, light)
		}
		c.b(37, 27, 18, 8, ink)
		c.b(10, 5, 71, 2, light)
		c.b(7, 7, 61, 1, mint)
	}
	// Twin glass doors.
	for _, x := range []int{26, 56} {
		c.b(x, 12, 10, 25, ink)
		for _, z := range []int{x + 1, x + 6} {
			c.b(z, 14, 3, 18, blue)
			c.b(z, 16, 3, 6, dusk)
			c.b(z, 22, 3, 1, 0xf28881)
			c.b(z, 26, 3, 1, mint)
			c.b(z, 34, 3, 1, 0xb85b76)
		}
	}
	// Golden transit badge.
	c.b(43, 29, 5, 5, light)
	c.b(44, 30, 3, 2, wine)
	for j := 0; j < 3; j++ {
		c.b(37+j, 29+j, 5-j, 1, light)
		c.b(49, 29+j, 5-j, 1, light)
	}
	for _, x := range []int{15, 51} {
		c.o(x, 37, 6, 6, ink)
		c.o(x, 37, 4, 4, 0x545078)
		c.o(x, 37, 3, 3, light)
		c.o(x, 37, 2, 2, blue)
		c.b(x-1, 36, 2, 2, white)
	}
	// Headboard and amber dot-matrix line number.
	c.b(68, 9, 19, 3, coral)
	c.b(69, 12, 20, 20, blue)
	c.b(68, 10, 20, 7, ink)
	c.b(74, 11, 4, 5, light)
	c.b(75, 12, 2, 3, ink)
	c.b(81, 11, 1, 5, light)
	c.b(80, 12, 1, 1, light)
	c.b(80, 15, 3, 1, light)
	for i := 0; i < 10; i++ {
		c.b(69, 17+i, 20+i/3, 1, []int{0x3d3567, 0x55437c, 0x664684, 0x824f95, 0xac5996, 0xc96a8e, 0xef8385, 0xffa788, 0x573858, blue}[i])
	}
	c.line(70, 23, 76, 17, 1, 0xffbea1)
	c.line(73, 23, 79, 17, 1, 0xf08c96)
	c.b(80, 17, 1, 10, ink)
	c.b(69, 27, 23, 2, mint)
	c.b(69, 29, 23, 6, wine)
	c.b(69, 35, 22, 2, coral)
	c.b(71, 37, 19, 1, blue)
	for _, x := range []int{69, 86} {
		c.b(x, 30, 6, 4, ink)
		c.b(x+1, 30, 4, 3, light)
		c.b(x+1, 31, 4, 1, white)
	}
	c.b(77, 31, 7, 2, ink)
	c.b(78, 35, 5, 2, white)
	c.b(65, 17, 3, 6, ink)
	c.b(93, 17, 2, 5, ink)
	c.b(90, 17, 4, 1, ink)
	return c.RGBA
}
