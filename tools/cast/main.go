// Command cast draws the Linea 01 sprite strips. Run go run ./tools/cast
// from the repository root. No external fonts, models or image inputs.
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
)

const (
	size  = 40
	ink   = 0x21132d
	black = 0x332039
	white = 0xfff6df
	skin  = 0xffd7bb
	shade = 0xed977e
	blush = 0xfa7991
	gold  = 0xffbe47
	aqua  = 0x46fff2
	denim = 0x344163
	shoe  = 0xf24454
)

type look struct {
	name                                      string
	hair, low, gloss, rim, coat, fold, accent int
}

var cast = []look{
	{"alfredo", 0x37253a, 0x23182c, 0x694056, 0xbc7672, 0x3563a5, 0x28305c, 0x87cbf4},
	{"emo", 0x733080, 0x401c54, 0xbd58bc, 0xff9ad4, 0x402c52, 0x2d1f42, 0xe375e0},
	{"student", 0xb35a39, 0x723242, 0xed8d4a, 0xffcf81, 0x3e539e, 0x293461, 0xe7a454},
	{"kawaii", 0xfd6897, 0xb8396e, 0xffb7ac, 0xffefd0, 0xff90b3, 0xba426e, 0xffefcf},
	{"gyaru", 0xffaf39, 0xbf5741, 0xffdf77, 0xfffbcd, 0xb0a0eb, 0x735598, 0x19edf3},
}

type pen struct {
	*image.RGBA
	x, y int
}

func (c pen) at(x, y int) pen { return pen{c.RGBA, c.x + x, c.y + y} }
func (c pen) b(x, y, w, h, v int) {
	a := color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255}
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			c.SetRGBA(c.x+x+i, c.y+y+j, a)
		}
	}
}
func (c pen) o(x, y, w, h, v int) {
	for j := -h; j <= h; j++ {
		n := int(math.Round(float64(w) * math.Sqrt(1-float64(j*j)/float64(h*h+h/2))))
		c.b(x-n, y+j, n*2+1, 1, v)
	}
}
func (c pen) line(x, y, a, b, w, v int) {
	n := max(1, int(math.Abs(float64(x-a))), int(math.Abs(float64(y-b))))
	for i := 0; i <= n; i++ {
		c.b(x+i*(a-x)/n, y+i*(b-y)/n, w, w, v)
	}
}
func (c pen) heart(x, y, v int) {
	c.b(x-2, y-1, 2, 1, v)
	c.b(x+1, y-1, 2, 1, v)
	c.b(x-2, y, 5, 1, v)
	c.b(x-1, y+1, 3, 1, v)
	c.b(x, y+2, 1, 1, v)
}
func (c pen) locks(l look, x, y, w, h int) {
	c.o(x, y, w, h, ink)
	c.o(x, y, w-1, h-1, l.low)
	c.o(x-1, y-1, w-2, h-2, l.hair)
	c.b(x-w+2, y-2, 3, 1, l.gloss)
	c.b(x-w+3, y-3, 2, 1, l.rim)
}
func (c pen) back(l look, swing int) {
	switch l.name {
	case "chitarra":
		c.locks(l, -6, 16, 9, 11)
		c.locks(l, 6, 16, 6, 9)
	case "volley":
		c.locks(l, -10, 8, 6, 5)
		c.locks(l, -12+swing, 15, 4, 7)
	case "docente":
		c.locks(l, -6, 7, 6, 5)
	case "emo":
		c.locks(l, 0, 16, 11, 9)
	case "student", "gyaru":
		c.locks(l, -9, 11, 6, 6)
		c.locks(l, -12+swing, 17, 5, 8)
		c.locks(l, -14+swing, 22, 4, 5)
		c.b(-11, 6, 5, 5, l.coat)
		c.b(-11, 7, 4, 2, l.accent)
	case "kawaii":
		for _, x := range []int{-10, 10} {
			c.locks(l, x, 8, 5, 5)
			c.locks(l, x+swing, 18, 4, 8)
			c.b(x-3, 10, 7, 2, white)
			c.heart(x, 10, 0xdf3068)
		}
	}
}
func (c pen) face(l look, blink bool) {
	guy := l.player() || l.name == "bidello"
	c.o(0, 13, 10, 9, ink)
	c.o(0, 12, 9, 9, l.low)
	c.o(1, 16, 8, 6, ink)
	c.o(1, 16, 7, 5, shade)
	c.o(1, 15, 7, 5, skin)
	c.b(-2, 19, 7, 2, skin)
	c.o(-7, 16, 2, 2, shade)
	c.b(-8, 15, 2, 2, skin)
	// One intact pair of eyes, clear of the fringe and headphone rims.
	for _, x := range []int{-2, 5} {
		c.b(x-1, 14, 4, 4, skin)
		if blink {
			c.b(x-1, 16, 4, 1, ink)
		} else {
			c.b(x-1, 14, 4, 1, ink)
			c.b(x-1, 15, 3, 3, ink)
			c.b(x, 15, 1, 1, white)
			c.b(x, 17, 2, 1, l.gloss)
			if !guy {
				c.b(x+2, 14, 1, 1, ink)
			}
		}
		if !guy {
			c.b(x-2, 18, 3, 1, blush)
		}
	}
	c.b(1, 19, 3, 1, trimLip)
	if guy {
		c.b(0, 19, 4, 1, white)
		c.b(0, 20, 4, 1, ink)
		c.b(4, 19, 1, 1, ink)
		c.b(-6, 18, 3, 1, white)
	}
	if l.name == "kawaii" {
		c.b(0, 19, 4, 2, 0xb83254)
		c.b(1, 20, 2, 1, blush)
	}
	// Layered fringe with one highlight band, broken into asymmetric tufts.
	c.o(0, 8, 9, 5, l.hair)
	c.b(-9, 9, 3, 6, l.low)
	c.b(-8, 9, 2, 5, l.hair)
	if guy {
		if l.name == "alfredo" || l.name == "drip" {
			for _, a := range [][4]int{{-7, 7, -10, 5}, {-5, 6, -5, 2}, {-1, 5, 2, 2}, {5, 6, 9, 3}, {6, 8, 10, 7}} {
				c.line(a[0], a[1], a[2], a[3], 2, l.hair)
			}
		}
		c.b(-5, 10, 13, 4, skin)
		c.b(-5, 11, 4, 1, ink)
		c.b(4, 11, 4, 1, ink)
		c.b(-1, 9, 2, 2, l.hair)
		c.b(-3, 12, 2, 1, ink)
		c.b(4, 12, 2, 1, ink)
		c.b(1, 9, 3, 1, l.low)
		c.b(6, 9, 2, 2, l.low)
		c.b(-8, 7, 3, 1, l.gloss)
	} else {
		c.b(7, 9, 2, 6, l.hair)
		c.b(-5, 12, 12, 2, skin)
		c.b(-6, 10, 13, 3, l.hair)
		c.b(-6, 12, 1, 4, l.low)
		c.b(-4, 14, 1, 4, skin)
		c.b(-5, 12, 1, 2, l.hair)
		c.b(1, 12, 2, 2, l.hair)
		if l.name == "emo" {
			c.b(-6, 11, 8, 2, l.hair)
			c.b(-5, 13, 4, 1, l.low)
			c.b(0, 12, 1, 3, l.hair)
			c.b(3, 12, 4, 1, l.low)
		}
	}
	c.line(-7, 7, -4, 5, 2, l.gloss)
	c.b(-3, 5, 4, 1, l.gloss)
	c.b(3, 6, 3, 1, l.gloss)
	c.b(-5, 6, 2, 1, l.rim)
	c.b(-7, 8, 1, 1, l.rim)
	switch l.name {
	case "emo":
		c.o(-9, 16, 4, 5, ink)
		c.o(-9, 16, 3, 4, 0x473056)
		c.b(-11, 14, 1, 4, l.gloss)
		c.b(-10, 16, 3, 1, white)
		c.b(-9, 15, 1, 4, white)
		c.b(-9, 9, 2, 4, ink)
		c.b(-8, 7, 1, 4, l.rim)
		c.b(7, 10, 2, 1, white)
	case "student":
		for _, x := range []int{-3, 5} {
			c.b(x-2, 13, 5, 1, black)
			c.b(x-2, 18, 5, 1, black)
			c.b(x-3, 14, 1, 4, black)
			c.b(x+3, 14, 1, 4, black)
			c.b(x-2, 14, 1, 1, white)
		}
		c.b(0, 15, 3, 1, black)
		c.b(-8, 10, 4, 1, gold)
	case "kawaii":
		c.heart(7, 8, white)
		c.b(7, 8, 1, 1, blush)
		c.b(-6, 10, 3, 1, white)
		c.b(-5, 7, 2, 1, white)
	case "gyaru":
		c.b(-5, 6, 15, 4, ink)
		c.b(-4, 7, 13, 2, aqua)
		c.b(0, 6, 2, 4, l.hair)
		c.b(-3, 7, 2, 1, white)
		c.b(5, 7, 2, 1, white)
		c.b(-8, 18, 1, 3, gold)
		c.b(-7, 21, 2, 1, gold)
		c.b(-5, 19, 1, 2, gold)
	}
}

const trimLip = 0x9a4255

// The feet share a fixed baseline. The contact and passing poses alternate.
func (c pen) body(l look, step, bob int, dash, throw bool) {
	guy := l.player() || l.name == "bidello"
	for _, s := range []int{-1, 1} {
		x := s * 3
		foot := x
		if step != 0 {
			foot = s * step * 2
		}

		y := 33
		if step*s < 0 {
			y -= 2
		}
		trouser := denim
		boot := shoe
		if !guy {
			trouser = shade
			boot = l.fold
		}
		if l.name == "emo" {
			trouser = black
		}
		if l.name == "gyaru" {
			trouser = l.coat
			boot = aqua
		}
		if dash {
			foot -= 5
			y -= 2
		}
		c.line(x-1, 28, foot-1, y, 4, ink)
		c.line(x, 28, foot, y, 2, trouser)
		c.b(foot-1, y, 5, 3, boot)
		c.b(foot-1, y+3, 5, 1, white)
		c.b(foot+1, y+1, 2, 1, white)
	}
	t := c.at(0, bob)
	t.b(-5, 21, 12, 9, l.fold)
	t.b(-4, 21, 10, 8, l.coat)
	t.b(-1, 22, 5, 7, white)
	t.b(0, 22, 3, 2, shade)
	t.line(-5, 21, -3, 25, 2, l.accent)
	t.b(-4, 26, 1, 2, l.accent)
	t.b(4, 23, 1, 5, l.fold)
	t.b(5, 27, 1, 1, gold)
	t.b(-2, 28, 2, 1, l.accent)
	t.b(-4, 29, 10, 2, ink)
	t.b(0, 29, 2, 1, gold)
	if !guy && l.name != "gyaru" {
		t.b(-6, 28, 13, 4, l.fold)
		for i := -5; i < 6; i += 3 {
			t.b(i, 28, 2, 3, l.coat)
		}
		t.b(-6, 31, 13, 1, l.accent)
	}
	for _, s := range []int{-1, 1} {
		x, y := s*7, 26
		if step != 0 {
			x = s*7 - s*step
		}
		if step*s < 0 {
			y = 23
		}
		if dash && s < 0 {
			x = -13
			y = 22
		}
		if throw && s == 1 {
			x = 15
			y = 20
		}
		t.line(s*5-1, 22, x-1, y, 4, ink)
		t.line(s*5-1, 22, x-1, y, 3, l.coat)
		t.b(x-1, y, 3, 1, l.accent)
		t.b(x-1, y+1, 3, 2, skin)
		t.b(x+1, y+2, 1, 1, shade)
	}
	switch l.name {
	case "emo":
		t.b(-3, 22, 7, 6, black)
		t.b(0, 23, 1, 4, white)
		t.b(-1, 24, 3, 1, white)
	case "student":
		t.b(1, 23, 8, 7, ink)
		t.b(2, 24, 6, 5, 0xa83756)
		t.b(3, 24, 5, 1, white)
		t.b(1, 27, 3, 2, skin)
	case "kawaii":
		t.line(5, 22, -4, 27, 1, ink)
		t.heart(-4, 28, 0xdf2857)
		t.b(-5, 27, 1, 1, white)
	case "gyaru":
		t.b(7, 20, 5, 8, ink)
		t.b(8, 21, 3, 5, aqua)
		t.b(8, 22, 1, 1, white)
		t.b(6, 25, 3, 2, skin)
	}
}
func frame(l look, i int) *image.RGBA {
	canvas := image.NewRGBA(image.Rect(0, 0, size, size))
	c := pen{canvas, 20, 1}
	step := []int{0, 0, 0, 4, 1, -2, -4, -1, 2, 3, 1}[i]
	bob := []int{0, 1, 0, 0, -1, -1, 0, -1, -1, 1, 0}[i]
	lean := 0
	if i >= 3 && i <= 8 {
		lean = 2
	}
	if i == 9 {
		lean = 5
		if l.name == "chicken" {
			lean = 4
		}
		bob = 3
	}
	head := c.at(lean, bob)
	head.back(l, -step/3)
	c.body(l, step, bob, i == 9, i == 10)
	head.face(l, i == 2)
	c.costume(l, lean, bob)
	head.accessory(l, bob)
	return outline(canvas)
}

func outline(canvas *image.RGBA) *image.RGBA {
	size := canvas.Bounds().Dx()
	dst := image.NewRGBA(canvas.Bounds())
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if canvas.RGBAAt(x, y).A > 0 {
				for _, o := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
					dst.SetRGBA(x+o[0], y+o[1], color.RGBA{33, 19, 45, 255})
				}
			}
		}
	}
	draw.Draw(dst, dst.Bounds(), canvas, image.Point{}, draw.Over)
	return dst
}
func save(path string, img image.Image) {
	f, e := os.Create(path)
	if e != nil {
		panic(e)
	}
	if e = png.Encode(f, img); e != nil {
		panic(e)
	}
	if e = f.Close(); e != nil {
		panic(e)
	}
}
func export(looks []look, name string, dim, n, scale int, poses []int, paint func(look, int) *image.RGBA) {
	preview := image.NewRGBA(image.Rect(0, 0, len(looks)*dim*scale, len(poses)*dim*scale))
	for j, l := range looks {
		count := n
		if l.player() {
			count = 11
		}
		sheet := image.NewRGBA(image.Rect(0, 0, dim*count, dim))
		for i := 0; i < count; i++ {
			f := paint(l, i)
			draw.Draw(sheet, f.Bounds().Add(image.Pt(i*dim, 0)), f, image.Point{}, draw.Src)
		}
		save("assets/sprites/characters/linea_"+l.name+".png", sheet)
		for row, idx := range poses {
			for y := 0; y < dim; y++ {
				for x := 0; x < dim; x++ {
					c := sheet.RGBAAt(idx*dim+x, y)
					if c.A == 0 {
						c = color.RGBA{byte(57 + j*6), 40, 76, 255}
					}
					dx, dy := (j*dim+x)*scale, (row*dim+y)*scale
					draw.Draw(preview, image.Rect(dx, dy, dx+scale, dy+scale), image.NewUniform(c), image.Point{}, draw.Src)
				}
			}
		}
	}
	save("dist/anteprime/linea-"+name+".png", preview)
}

func main() {
	if err := os.MkdirAll("dist/anteprime", 0755); err != nil {
		panic(err)
	}
	save("assets/sprites/world/bus_linea.png", shuttle(false))
	save("assets/sprites/world/bus_linea_gold.png", shuttle(true))
	export(campus, "campus", size, 9, 5, []int{0, 3, 6}, frame)
	export(cast, "cast", size, 9, 5, []int{0, 3, 6}, frame)
	export(outfits, "costumi", size, 11, 5, []int{0, 9, 10}, frame)
	export(bosses, "boss", bossSize, 4, 4, []int{0, 3}, bossFrame)
}
