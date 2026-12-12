package input

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var Defaults = [10]ebiten.Key{ebiten.KeyW, ebiten.KeyA, ebiten.KeyS, ebiten.KeyD, ebiten.KeySpace, ebiten.KeyQ, ebiten.KeyF, ebiten.KeyR, ebiten.KeyE, ebiten.KeyTab}

func Label(k ebiten.Key) string {
	switch k {
	case ebiten.KeySpace:
		return "SPAZIO"
	case ebiten.KeyTab:
		return "TAB"
	}
	return k.String()
}
func allowed(k ebiten.Key) bool {
	switch k {
	case ebiten.KeySpace, ebiten.KeyTab:
		return true
	case ebiten.KeyI, ebiten.KeyJ, ebiten.KeyK, ebiten.KeyL, ebiten.KeyP:
		return false
	}
	return k >= ebiten.KeyA && k <= ebiten.KeyZ
}

// Decode all or none: a partial, duplicate or invalid profile must remain playable.
func Bindings(names [10]string) [10]ebiten.Key {
	var out [10]ebiten.Key
	for i, name := range names {
		found := false
		for k := ebiten.Key(0); k <= ebiten.KeyMax; k++ {
			if allowed(k) && k.String() == name {
				out[i] = k
				found = true
				break
			}
		}
		if !found {
			return Defaults
		}
		for j := 0; j < i; j++ {
			if out[j] == out[i] {
				return Defaults
			}
		}
	}
	return out
}
func Rebind(names *[10]string, index int, k ebiten.Key) bool {
	if !allowed(k) || index < 0 || index >= len(Defaults) {
		return false
	}
	keys := Bindings(*names)
	for i, old := range keys {
		if old == k {
			keys[i] = keys[index]
			break
		}
	}
	keys[index] = k
	for i, key := range keys {
		names[i] = key.String()
	}
	return true
}
func CaptureKey() (ebiten.Key, bool) {
	var buf [8]ebiten.Key
	keys := inpututil.AppendJustPressedKeys(buf[:0])
	if len(keys) == 0 {
		return 0, false
	}
	return keys[0], true
}

// PracticeStartPressed is checked after Read, outside minigames and shop menus.
func (r *Reader) PracticeStartPressed() bool {
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		return true
	}
	return len(r.gamepadIDs) > 0 && inpututil.IsStandardGamepadButtonJustPressed(r.gamepadIDs[0], ebiten.StandardGamepadButtonRightTop)
}
