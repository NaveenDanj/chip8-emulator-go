package chip8

type DisplayModule struct {
	Screen [32][64]byte
}

func NewDisplayModule() *DisplayModule {
	return &DisplayModule{}
}

func (d *DisplayModule) ClearScreen() {
	d.Screen = [32][64]byte{}
}

func (d *DisplayModule) DrawSprite(x, y byte, spriteData []byte) bool {
	collided := false
	for row, spriteByte := range spriteData {
		for col := 0; col < 8; col++ {
			if spriteByte&(0x80>>col) != 0 {
				px := (x + byte(col)) % 64
				py := (y + byte(row)) % 32
				if d.Screen[py][px] == 1 {
					collided = true
				}
				d.Screen[py][px] ^= 1
			}
		}
	}
	return collided
}

func (d *DisplayModule) GetPixel(x, y byte) byte {
	return d.Screen[y][x]
}

func (d *DisplayModule) SetPixel(x, y byte, value byte) {
	d.Screen[y][x] = value
}

func (d *DisplayModule) TogglePixel(x, y byte) {
	d.Screen[y][x] ^= 1
}
