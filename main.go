package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/naveendanj/chip8-go/internal/chip8"
	"github.com/naveendanj/chip8-go/internal/emulator"
	"github.com/naveendanj/chip8-go/internal/renderer"
)

func main() {
	memory := chip8.NewMemoryModule()
	display := chip8.NewDisplayModule()
	keyboard := chip8.NewKeyboardModule()
	timers := chip8.NewTimerModule()
	cpu := chip8.NewCPUModule(memory, display, keyboard, timers)

	renderer := renderer.NewRenderer(display)

	emu := &emulator.Emulator{
		CPU:      cpu,
		Timers:   timers,
		Display:  display,
		Keyboard: keyboard,
		Renderer: renderer,
	}

	ebiten.SetWindowSize(64*renderer.Scale, 32*renderer.Scale)
	ebiten.SetWindowTitle("CHIP-8 Emulator")

	if err := ebiten.RunGame(emu); err != nil {
		log.Fatal(err)
	}
}
