package main

import (
	"github.com/naveendanj/chip8-go/internal/chip8"
)

func main() {
	memory := chip8.NewMemoryModule()
	display := chip8.NewDisplayModule()
	keyboard := chip8.NewKeyboardModule()
	timers := chip8.NewTimerModule()
	cpu := chip8.NewCPUModule(memory, display, keyboard, timers)

	go timerRunner(timers)

	for {
		keyboard.UpdateKeys()
		cpu.CPUCycle()
	}

}

func timerRunner(timer *chip8.TimerModule) {
	for {
		timer.StartTimers()
	}
}
