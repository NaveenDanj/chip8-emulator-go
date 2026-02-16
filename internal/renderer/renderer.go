package renderer

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/naveendanj/chip8-go/internal/chip8"
)

const SCALE = 10

type Renderer struct {
	Display *chip8.DisplayModule
}

func NewRenderer(display *chip8.DisplayModule) *Renderer {
	return &Renderer{
		Display: display,
	}
}

func (r *Renderer) Draw(screen *ebiten.Image) {

	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {

			if r.Display.Screen[y][x] == 1 {

				rect := ebiten.NewImage(SCALE, SCALE)
				rect.Fill(color.White)

				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(float64(x*SCALE), float64(y*SCALE))
				screen.DrawImage(rect, op)
			}
		}
	}
}
