package render

import (
	"girlbusAG/internal/game"
	"image"
	"math"
	"math/rand"
)

func (p streetPainter) oval(x, y, rx, ry, c int) {
	for i := -ry; i <= ry; i++ {
		span := int(math.Sqrt(1-float64(i*i)/float64(ry*ry)) * float64(rx))
		p.box(x-span, y+i, 2*span+1, 1, c)
	}
}

// Each crown shares the same branch silhouette and collision point.
func floweringTree(variant int) *image.RGBA {
	p := streetPainter{image.NewRGBA(image.Rect(0, 0, 72, 76)), rand.New(rand.NewSource(615))}
	palette := [...]int{0x562957, 0x972d63, 0xd64474, 0xff7992, 0xffb594, 0xffe6bc}
	if variant == 1 {
		palette = [...]int{0x282946, 0x28505b, 0x387559, 0x79a64e, 0xe0bb51, 0xffdf85}
	}
	p.oval(36, 71, 16, 4, iron)
	p.oval(35, 70, 15, 3, trim)
	for i := 0; i < 34; i++ {
		x := 34 + int(2*math.Sin(float64(i)*.19))
		p.box(x-4, 38+i, 10, 1, iron)
		p.box(x-3, 38+i, 4, 1, trim)
		p.box(x-3, 38+i, 1, 1, 0xe98b6f)
		if i < 19 {
			p.box(16+i, 37+i, 4, 3, iron)
			p.box(51-i, 39+i, 4, 3, iron)
		}
	}
	for _, a := range [][3]int{{34, 34, 19}, {49, 31, 16}, {15, 34, 12}, {58, 35, 11}, {25, 25, 17}, {44, 21, 15}, {29, 15, 12}} {
		x, y, size := a[0], a[1], a[2]
		p.oval(x, y, size, size*3/4, palette[0])
		for j := 0; j < 90; j++ {
			dx, dy := p.Intn(2*size)-size, p.Intn(2*size)-size
			if dx*dx+dy*dy > size*size {
				continue
			}
			k := max(0, min(4, 2+p.Intn(2)-(dx+dy*2)/size))
			px, py := x+dx, y+dy*3/4
			p.oval(px, py, 4, 3, palette[k])
			p.box(px-3, py-2, 3, 2, palette[k+1])
			p.box(px+2, py, 2, 2, palette[max(k-1, 0)])
		}
	}
	return p.RGBA
}

func (p streetPainter) gardens() {
	for _, x := range []int{336, 944} {
		y := 400
		for i := 0; i < 4; i++ {
			c := []int{iron, 0xd48a7a, 0xffc384, 0x443650}[i]
			p.oval(x, y, 85-i*2, 56-i*2, c)
		}
		for j := 0; j < 1700; j++ {
			a, b := p.Intn(154)-77, p.Intn(94)-47
			if a*a*47*47+b*b*77*77 > 77*77*47*47 {
				continue
			}
			c := []int{0x417560, 0x396450, 0x679957, 0x50865e}[p.Intn(4)]
			p.oval(x+a, y+b, 4, 2, c)
			if j%13 == 0 {
				p.box(x+a, y+b, 2, 2, 0xffb098)
			}
		}
		for i := -5; i <= 5; i++ {
			for j := -1; j < 2; j++ {
				px, py := x+i*14-6, y+j*8
				p.box(px, py, 13, 7, 0xb57c74)
				p.box(px, py, 12, 5, 0xe4aa86)
			}
		}
		for j := 0; j < 240; j++ {
			dx, dy := p.Intn(230)-115, p.Intn(172)-86
			if dx*dx+dy*dy > 112*112 {
				continue
			}
			p.box(x+dx, y+dy, 2, 1, []int{0xffb4a0, 0xc05873, 0xec8594}[j%3])
		}
	}
}

func (p streetPainter) shopWall(x, c int, k game.PropKind) {
	p.box(x-5, 0, 106, 126, c)
	p.upperFloor(x, k, c)
	p.box(x-5, 60, 106, 6, iron)
	p.box(x-5, 61, 106, 2, sun)
	p.box(x, 66, 96, 60, blendRGB(c, iron, .45))
	for _, a := range []int{x - 5, x + 91} {
		p.box(a, 65, 10, 62, trim)
		for i := 0; i < 8; i++ {
			p.box(a, 65+i*7, 9, 6, c)
			p.box(a, 65+i*7, 2, 6, sun)
		}
		p.box(a, 117, 10, 11, iron)
		p.box(a+1, 117, 8, 2, 0xffbc8c)
		for j := 0; j < 45; j++ {
			xx, yy := a+p.Intn(8), 64+p.Intn(22)
			p.box(xx, yy, 3, 3, ivy)
			p.box(xx, yy, 2, 1, 0x91aa58)
			if j%6 == 0 {
				p.box(xx, yy, 2, 2, rose)
			}
		}
	}
	p.box(x-6, 126, 108, 3, trim)
	p.box(x-6, 126, 108, 1, 0xffba8c)
}
