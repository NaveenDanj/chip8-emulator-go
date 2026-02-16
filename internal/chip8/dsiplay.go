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

	isCollide := false

	for row, spriteByte := range spriteData {

		for col := 0; col < 8; col++ {
			if (spriteByte & (0x80 >> col)) != 0 {
				if d.GetPixel((x+byte(col))%64, (y+byte(row))%32) == 1 {
					isCollide = true
				}
				d.TogglePixel((x+byte(col))%64, (y+byte(row))%32)
			}
		}

	}

	return isCollide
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
