package render

import (
	"girlbusAG/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
)

// DrawPixelFrame uses stepped corners aligned to the virtual pixel grid.
func DrawPixelFrame(d *ebiten.Image, b game.Rect, face, edge color.Color) {
	fill := func(x, y, w, h float32, c color.Color) {
		vector.DrawFilledRect(d, x+4, y, w-8, h, c, false)
		vector.DrawFilledRect(d, x+2, y+1, 2, h-2, c, false)
		vector.DrawFilledRect(d, x+w-4, y+1, 2, h-2, c, false)
		vector.DrawFilledRect(d, x+1, y+2, 1, h-4, c, false)
		vector.DrawFilledRect(d, x+w-2, y+2, 1, h-4, c, false)
		vector.DrawFilledRect(d, x, y+4, 1, h-8, c, false)
		vector.DrawFilledRect(d, x+w-1, y+4, 1, h-8, c, false)
	}
	fill(b.X-1, b.Y-1, b.W+2, b.H+4, runInk)
	fill(b.X, b.Y, b.W, b.H, edge)
	fill(b.X+1, b.Y+1, b.W-2, b.H-2, face)
	vector.DrawFilledRect(d, b.X+5, b.Y+1, b.W-10, 1, Premul(255, 199, 255, 64), false)
}

// The same two-tone marks identify routes, health and wanted level.
var (
	heartMark   = []string{"..###...###..", ".#####.#####.", "##++#########", "#+###########", "#############", "#############", ".##########-.", "..########-..", "...######-...", "....####-....", ".....##-.....", "......-......"}
	starMark    = []string{"......#......", ".....###.....", ".....#+#.....", "....##+##....", "#############", ".##+#######-.", "..########-..", "...######-...", "...#######...", "..########-..", "..###...##-..", "..#.......-.."}
	headsetMark = []string{"....#####....", "..##+++++##..", ".##.......##.", ".#.........#.", "##.........##", "##.........##", "####.....####", "#+##.....##+#", "#+##.....##+#", "#+##.....##+#", "####.....####", ".##-.....-##."}
	bookMark    = []string{"....#########", "...#+++++++#-", "..#########-.", "..#++++++++-.", "..##########.", "...---------.", "..##########.", ".#++++++++#-.", "##########-..", "#+++++++++-..", "###########..", ".---------..."}
	boltMark    = []string{"......######.", ".....#####+..", "....#####+...", "...#####+....", "..#####-.....", ".###########.", "###########..", ".....####-...", "....####-....", "...####-.....", "...##-.......", "..#-.........", ".-..........."}
)

func emblem(d *ebiten.Image, rows []string, x, y, k float32, tint color.RGBA) {
	for layer := 0; layer < 2; layer++ {
		for j, row := range rows {
			for i := 0; i < len(row); {
				ch := row[i]
				a := i
				i++
				for i < len(row) && row[i] == ch {
					i++
				}
				if ch == '.' {
					continue
				}
				px, py, w := x+float32(a)*k, y+float32(j)*k, float32(i-a)*k
				if layer == 0 {
					vector.DrawFilledRect(d, px-1, py-1, w+2, k+3, runInk, false)
					continue
				}
				c := tint
				if ch == '+' {
					c = runCream
				} else if ch == '-' {
					c = color.RGBA{tint.R / 2, tint.G / 2, tint.B / 2, 255}
				}
				vector.DrawFilledRect(d, px, py, w, k, c, false)
			}
		}
	}
}

// Seven rows per digit keep the clock sharp at 640x360.
func drawClock(d *ebiten.Image, text string) {
	digits := [10][7]byte{
		{14, 27, 27, 27, 27, 27, 14}, {6, 14, 6, 6, 6, 6, 15}, {30, 3, 3, 14, 24, 24, 31},
		{30, 3, 3, 14, 3, 3, 30}, {3, 7, 15, 27, 31, 3, 3}, {31, 24, 24, 30, 3, 3, 30},
		{14, 24, 24, 30, 27, 27, 14}, {31, 3, 6, 6, 12, 12, 12}, {14, 27, 27, 14, 27, 27, 14}, {14, 27, 27, 15, 3, 3, 14},
	}
	x := float32(291)
	for _, digit := range text {
		if digit == ':' {
			for _, y := range []float32{9, 16} {
				vector.DrawFilledRect(d, x+1, y, 3, 3, runPink, false)
			}
			x += 8
			continue
		}
		for j, row := range digits[digit-'0'] {
			for i := 0; i < 5; i++ {
				if row&(16>>i) != 0 {
					vector.DrawFilledRect(d, x+float32(i*2), 7+float32(j*2), 2, 2, runCream, false)
				}
			}
		}
		x += 13
	}
}
