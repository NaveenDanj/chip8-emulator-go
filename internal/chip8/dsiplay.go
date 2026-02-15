package chip8

type DisplayModule struct {
	Screen [32][64]byte
}

func (d *DisplayModule) ClearScreen() {
	d.Screen = [32][64]byte{}
}

func (d *DisplayModule) DrawSprite(x, y byte, spriteData []byte) {
	// pass
}

func (d *DisplayModule) GetPixel(x, y byte) byte {
	return d.Screen[x][y]
}

func (d *DisplayModule) SetPixel(x, y byte, value byte) {
	d.Screen[x][y] = value
}

func (d *DisplayModule) TogglePixel(x, y byte) {
	d.Screen[x][y] ^= 1
}
