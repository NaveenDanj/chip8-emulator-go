package emulator

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/naveendanj/chip8-go/internal/chip8"
	"github.com/naveendanj/chip8-go/internal/renderer"
)

type Emulator struct {
	CPU      *chip8.CPUModule
	Timers   *chip8.TimerModule
	Display  *chip8.DisplayModule
	Keyboard *chip8.KeyboardModule
	Renderer *renderer.Renderer
}

func (e *Emulator) Update() error {

	for i := 0; i < 1000; i++ {
		e.CPU.CPUCycle()
	}
	e.Keyboard.UpdateKeys()

	return nil
}

func (e *Emulator) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	e.Renderer.Draw(screen)
}

func (e *Emulator) Layout(w, h int) (int, int) {
	return e.Renderer.Layout(w, h)
}
