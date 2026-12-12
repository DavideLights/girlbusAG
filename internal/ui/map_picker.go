package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"girlbusAG/assets"
	"girlbusAG/internal/game"
	"girlbusAG/internal/input"
	"girlbusAG/internal/meta"
	"girlbusAG/internal/render"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	titleMapCity = iota
	titleMapCampus
	titleMapBeach
	titleMapCount
)
const travelTicks = 72

type mapPoint struct{ x, y float32 }
type destination struct {
	at                                   mapPoint
	name, headline, description, feature string
	accent                               color.RGBA
}

var (
	linePanel = game.Rect{X: 30, Y: 144, W: 260, H: 81}
	routeBack = game.Rect{X: 33, Y: 304, W: 84, H: 28}
	routePrev = game.Rect{X: 259, Y: 304, W: 38, H: 28}
	routeNext = game.Rect{X: 350, Y: 304, W: 38, H: 28}
	routeLab  = game.Rect{X: 515, Y: 267, W: 91, H: 65}
	routePlay = game.Rect{X: 412, Y: 267, W: 95, H: 65}
	garage    = mapPoint{42, 265}
	routeRed  = dusk(0xf13343)
	mapCards  = [titleMapCount]destination{
		{mapPoint{101, 161}, game.Lines[0].Name, "Portici e Naviglio", "Tra i portici e il Naviglio", "4 minigiochi   /   4 boss", menuTeal},
		{mapPoint{288, 113}, game.Lines[1].Name, "Atrio del campus", "Musica, volley, penna e panno", "4 prove   /   Bus dai portali", guideLilac},
		{mapPoint{313, 256}, "Spiaggia", "Fermata sul lungomare", "Palme e chioschi al tramonto", "Sulla costa sud", menuGold},
	}
)

// A quadratic arc joins the current bus position to the destination.
// Retargeting mid-trip starts exactly where the bus is now.
type routeTrip struct {
	target         int
	from, control  mapPoint
	ticks, arrival int
	initialRide    float32
}

func (t routeTrip) progress() float32 {
	u := 1 - float32(t.ticks)/travelTicks
	return u * u * (3 - 2*u)
}

// Only lift toward the station marker at either end of the journey.
func (t routeTrip) rideHeight() float32 {
	u := t.progress()
	return min(1, t.initialRide+u*7, (1-u)*7)
}

func (t routeTrip) point(u float32) mapPoint {
	to := mapCards[t.target].at
	v := 1 - u
	return mapPoint{v*v*t.from.x + 2*v*u*t.control.x + u*u*to.x, v*v*t.from.y + 2*v*u*t.control.y + u*u*to.y}
}

func (t *routeTrip) depart(from mapPoint, to int, calm bool) {
	end := mapCards[to].at
	bend := float32(.32)
	if end.x < from.x {
		bend = -bend
	}
	// Bend the southern link towards the shore in either direction.
	if end.y+from.y > 390 {
		bend = -bend
	}
	dx, dy := end.x-from.x, end.y-from.y
	*t = routeTrip{target: to, from: from, control: mapPoint{from.x + dx*.5 + dy*bend, from.y + dy*.5 - dx*bend}, ticks: travelTicks}
	if calm || from == end {
		t.ticks = 0
	}
}

func routeDirection(in input.MenuInput, wheel bool) int {
	if in.Left || wheel && in.MapScroll < 0 {
		return -1
	}
	if in.Right || wheel && in.MapScroll > 0 {
		return 1
	}
	return 0
}

func (m *Manager) openRouteMap(calm bool) {
	m.OpenScene(SceneRoutes, SceneTitle)
	m.trip.depart(garage, m.line, calm)
}

func stationLabel(i int) game.Rect {
	c := mapCards[i]
	width := float32(render.TextPixelWidth(c.name, 1) + 36)
	return game.Rect{X: c.at.x - width/2, Y: c.at.y + 14, W: width, H: 21}
}

func stationAt(x, y float32) int {
	for i, c := range mapCards {
		dx, dy := x-c.at.x, y-c.at.y
		if dx*dx+dy*dy <= 18*18 || stationLabel(i).Contains(x, y) {
			return i
		}
	}
	return -1
}

func (m *Manager) previewIndex() int {
	if m.usingPointer {
		if i := stationAt(m.pointerX, m.pointerY); i >= 0 {
			return i
		}
	}
	return m.trip.target
}

func (m *Manager) updateRouteMap(in input.MenuInput, calm bool) Result {
	t := &m.trip
	if calm {
		t.ticks, t.arrival = 0, 0
	}
	click := func(box game.Rect) bool { return in.MouseLeftJustPressed && box.Contains(in.MouseX, in.MouseY) }
	if in.Back || click(routeBack) {
		m.OpenScene(SceneTitle, SceneTitle)
		return Result{PlaySFX: true}
	}
	dir := routeDirection(in, true)
	if click(routePrev) {
		dir = -1
	}
	if click(routeNext) {
		dir = 1
	}
	next := t.target
	if dir != 0 {
		next = (t.target + dir + titleMapCount) % titleMapCount
		m.usingPointer = false
	} else if in.MouseLeftJustPressed {
		if i := stationAt(in.MouseX, in.MouseY); i >= 0 {
			next = i
		}
	}
	if next != t.target {
		ride := t.rideHeight()
		t.depart(t.point(t.progress()), next, calm)
		t.initialRide = ride
		if next != titleMapBeach {
			m.line = next
		}
		return Result{PlaySFX: true}
	}
	if t.target != titleMapBeach {
		if click(routeLab) || in.Lab {
			if t.target == titleMapCampus {
				return Result{Action: ActionCampusLab, PlaySFX: true}
			}
			return Result{Action: ActionStartTutorial, PlaySFX: true}
		}
		if in.Confirm || click(routePlay) {
			return Result{Action: m.lineAction(), PlaySFX: true}
		}
	}
	if t.ticks > 0 {
		t.ticks--
		if t.ticks == 0 {
			t.arrival = 22
			return Result{Arrival: true}
		}
	} else if t.arrival > 0 {
		t.arrival--
	}
	return Result{}
}

func drawRouteBus(d *ebiten.Image, r *render.Renderer, save *meta.SaveData, t routeTrip) {
	u := t.progress()
	pos := t.point(u)
	key := assets.SpriteBusNeon
	if save.Profile.SelectedBusSkin == meta.BusGoldDrift {
		key = assets.SpriteBusGold
	}
	end := mapCards[t.target].at
	facing := 1.
	if t.from.x > end.x {
		facing = -1
	}
	// Park above the pin. Settle the wheels onto the red line while driving.
	ride := t.rideHeight()
	bounce := math.Sin(float64(t.ticks)*.52) * float64(ride)
	height := float64(22 - 12*ride)
	tilt := float64(ride) * .13 * math.Atan2(float64(end.y-t.from.y), math.Abs(float64(end.x-t.from.x))) * facing
	cx, cy := math.Round(float64(pos.x)), math.Round(float64(pos.y)-height+bounce)
	if ride > 0 {
		for j := 0; j < 3; j++ {
			age := (travelTicks - t.ticks + 5*j) % 15
			p := t.point(max(0, u-float32(age)/55))
			x, y := p.x-float32(facing)*19, p.y-float32(age)/2
			vector.DrawFilledCircle(d, x, y, float32(age)/4+1, render.PremulColor(menuCream, uint8(float32(15-age)*13*ride)), false)
		}
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-48, -24)
	op.GeoM.Scale(.5*facing, .5)
	op.GeoM.Rotate(tilt)
	op.GeoM.Translate(cx, cy)
	fill(d, pos.x-21, float32(cy)+9, 42, 3, render.PremulColor(menuInk, 108))
	d.DrawImage(r.Sprites().Get(key), &op)
	if t.arrival > 0 {
		// A short burst around the parked bus leaves the label unobstructed.
		f := float32(t.arrival) / 22
		for j := 0; j < 6; j++ {
			a := float64(j) * math.Pi / 3
			x, y := pos.x+float32(math.Cos(a))*(42-18*f), float32(cy)+float32(math.Sin(a))*(23-11*f)
			ink := render.PremulColor(menuCream, uint8(f*255))
			fill(d, x-3, y, 7, 1, ink)
			fill(d, x, y-3, 1, 7, ink)
		}
	}
}

func (m *Manager) drawRouteMap(d *ebiten.Image, r *render.Renderer, save *meta.SaveData) {
	if m.atlas == nil {
		m.atlas = ebiten.NewImageFromImage(paintAtlas())
	}
	screenShade(d, 152)
	menuBoard(d, 18, 10, 604, 337, guideSky)
	m.icon(d, homeMap, 45, 28, .75)
	menuHeading(d, r, "Mappa", 72, 12)
	fill(d, 31, 49, 360, 249, menuRule)
	clip := image.Rect(32, 50, 390, 297)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(32, 50)
	d.DrawImage(m.atlas.SubImage(clip).(*ebiten.Image), op)
	index := m.previewIndex()
	t := m.trip
	u := t.progress()
	for _, stroke := range []struct {
		w   float32
		ink color.RGBA
	}{{7, dusk(0xffedc3)}, {5, dusk(0x9a2c39)}, {3, routeRed}} {
		prev := t.from
		for i := 1; i <= 64; i++ {
			p := t.point(min(u, float32(i)/64))
			if p != prev {
				vector.StrokeLine(d, prev.x, prev.y, p.x, p.y, stroke.w, stroke.ink, true)
			}
			prev = p
			if float32(i)/64 >= u {
				break
			}
		}
	}
	for i := 1; i < 12; i++ {
		if u < float32(i)/12 {
			break
		}
		p := t.point(float32(i) / 12)
		vector.DrawFilledCircle(d, p.x, p.y, 1.3, menuCream, true)
	}
	if t.from == garage {
		vector.DrawFilledCircle(d, garage.x, garage.y, 4, menuInk, true)
		vector.DrawFilledCircle(d, garage.x, garage.y, 3, routeRed, true)
	}
	for i, c := range mapCards {
		x, y := c.at.x, c.at.y
		edge := menuCream
		if i == index {
			edge = c.accent
			radius := float32(14)
			if !save.Settings.Calm {
				radius += float32(math.Sin(float64(m.titleTime)*.085)) * 1.6
			}
			vector.StrokeCircle(d, x, y, radius, 2, menuInk, true)
			vector.StrokeCircle(d, x, y, radius-1, 2, edge, true)
		}
		vector.DrawFilledCircle(d, x, y, 10, menuInk, true)
		vector.DrawFilledCircle(d, x, y, 8, menuCream, true)
		dot := dusk(0x644365)
		if i == t.target {
			dot = routeRed
		}
		vector.DrawFilledCircle(d, x, y, 5, dot, true)
		fill(d, x-2, y-3, 3, 2, menuCream)
		box := stationLabel(i)
		pos := t.point(u)
		if pos.x > box.X-24 && pos.x < box.X+box.W+24 && pos.y > box.Y-2 && pos.y < box.Y+box.H+27 {
			continue
		}
		render.DrawPixelFrame(d, box, menuInk, edge)
		if i < len(game.Lines) && save.Profile.Records[game.Lines[i].ID].Wins > 0 {
			vector.DrawFilledCircle(d, box.X+box.W, box.Y+1, 9, menuInk, false)
			drawStarOutlineIcon(d, box.X+box.W, box.Y+1, menuGold)
		}
		fill(d, box.X+3, box.Y+3, 18, 15, c.accent)
		r.DrawScaledText(d, fmt.Sprintf("%02d", i+1), int(box.X+6), int(box.Y+2), 1, menuInk, color.Transparent)
		r.DrawTextColored(d, c.name, int(box.X+26), int(box.Y+2), menuCream)
	}
	drawRouteBus(d, r, save, t)
	if t.ticks > 0 {
		r.DrawTextColored(d, "IN VIAGGIO", 299, 20, menuGold)
	} else {
		r.DrawTextColored(d, "Scegli una fermata", 259, 20, menuCream)
	}
	m.drawTicket(d, r, index, save)
	hover := func(b game.Rect) bool { return m.usingPointer && b.Contains(m.pointerX, m.pointerY) }
	drawMenuButton(d, r, routeBack, "HOME", menuButtonStyle{accent: menuCream, hovered: hover(routeBack)})
	m.icon(d, iconHouse, routeBack.X+14, routeBack.Y+14, .5)
	hint := "A/D o rotella"
	if r.PadActive {
		hint = "Croce SX / DX"
	}
	centerText(d, r, hint, 118, 310, 140, menuMuted)
	drawMapArrow(d, routePrev, -1, menuGold, hover(routePrev))
	drawMapArrow(d, routeNext, 1, menuGold, hover(routeNext))
	centerText(d, r, fmt.Sprintf("%02d/03", t.target+1), 298, 310, 51, menuGold)
}

func drawMapArrow(dst *ebiten.Image, box game.Rect, direction int, accent color.RGBA, hovered bool) {
	face := menuSurface
	ink := accent
	if hovered {
		face, ink = accent, menuInk
	}
	fill(dst, box.X+1, box.Y+3, box.W, box.H, menuInk)
	fill(dst, box.X, box.Y, box.W, box.H, menuRule)
	fill(dst, box.X+1, box.Y+1, box.W-2, box.H-2, face)
	x := box.X + 14
	y := box.Y + 8
	for row := 0; row < 11; row++ {
		dx := float32(direction * (min(row, 10-row) - 2))
		fill(dst, x+dx, y+float32(row), 3, 1, ink)
	}
}
