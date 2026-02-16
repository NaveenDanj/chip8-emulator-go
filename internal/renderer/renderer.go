package renderer

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/naveendanj/chip8-go/internal/chip8"
)

const SCALE = 10

var pixel *ebiten.Image

type Renderer struct {
	Display *chip8.DisplayModule
	Scale   int
}

func NewRenderer(display *chip8.DisplayModule) *Renderer {
	return &Renderer{
		Display: display,
		Scale:   SCALE,
	}
}

func (r *Renderer) Init() {
	pixel = ebiten.NewImage(r.Scale, r.Scale)
	pixel.Fill(color.White)
}

func (r *Renderer) Draw(screen *ebiten.Image) {

	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {

			if r.Display.Screen[y][x] == 1 {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(float64(x*r.Scale), float64(y*r.Scale))
				screen.DrawImage(pixel, op)
			}
		}
	}
}

func (r *Renderer) Update() error {
	return nil
}

func (r *Renderer) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 64 * r.Scale, 32 * r.Scale
}
