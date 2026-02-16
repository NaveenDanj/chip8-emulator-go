package main

import (
	"log"
	"os"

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

	cpu.Init()
	go timers.StartTimers()
	loadRomIntoMemory("./roms/IBM_Logo.ch8", memory)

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

func loadRomIntoMemory(path string, memory *chip8.MemoryModule) {

	file_data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Failed to read ROM file: %s", path)
	}

	for i, b := range file_data {
		memory.MemWriteByte(uint16(i+0x200), b)
	}

}
