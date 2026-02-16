package chip8

import "github.com/hajimehoshi/ebiten/v2"

type KeyboardModule struct {
	KeyState [16]bool
}

var keyMap = map[ebiten.Key]byte{
	ebiten.Key1: 0x1,
	ebiten.Key2: 0x2,
	ebiten.Key3: 0x3,
	ebiten.Key4: 0xC,

	ebiten.KeyQ: 0x4,
	ebiten.KeyW: 0x5,
	ebiten.KeyE: 0x6,
	ebiten.KeyR: 0xD,

	ebiten.KeyA: 0x7,
	ebiten.KeyS: 0x8,
	ebiten.KeyD: 0x9,
	ebiten.KeyF: 0xE,

	ebiten.KeyZ: 0xA,
	ebiten.KeyX: 0x0,
	ebiten.KeyC: 0xB,
	ebiten.KeyV: 0xF,
}

func NewKeyboardModule() *KeyboardModule {
	return &KeyboardModule{}
}

func (k *KeyboardModule) KeyPress(key uint8) {
	if key < 16 {
		k.KeyState[key] = true
	}
}

func (k *KeyboardModule) KeyRelease(key uint8) {
	if key < 16 {
		k.KeyState[key] = false
	}

}

func (k *KeyboardModule) IsKeyPressed(key uint8) bool {
	if key < 16 {
		return k.KeyState[key]
	}
	return false
}

func (k *KeyboardModule) Reset() {
	k.KeyState = [16]bool{}
}

// CALL THIS IN THE UPDATE FUNCTION OF THE GAME LOOP TO UPDATE THE KEYBOARD STATE
func (k *KeyboardModule) UpdateKeys() {
	k.Reset()
	for key, chipKey := range keyMap {
		if ebiten.IsKeyPressed(key) {
			k.KeyState[chipKey] = true
		}
	}
}
