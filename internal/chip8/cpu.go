package chip8

import (
	"fmt"
	"math/rand"
)

type CPUModule struct {
	V        [16]byte
	Index    uint16
	PC       uint16
	Stack    StackModule
	Timers   *TimerModule
	Memory   *MemoryModule
	Display  *DisplayModule
	Keyboard *KeyboardModule
}

func NewCPUModule(memory *MemoryModule, display *DisplayModule, keyboard *KeyboardModule, timers *TimerModule) *CPUModule {

	stack := StackModule{
		Stack:        [16]uint16{},
		StackPointer: 0,
	}

	return &CPUModule{
		PC:       0x200,
		Memory:   memory,
		Display:  display,
		Keyboard: keyboard,
		Stack:    stack,
	}
}

func (cpu *CPUModule) Init() {
	cpu.LoadFontset()
}

func (cpu *CPUModule) FetchInstruction() uint16 {
	highByte := cpu.Memory.MemReadByte(cpu.PC)
	lowByte := cpu.Memory.MemReadByte(cpu.PC + 1)
	cpu.PC += 2
	return uint16(highByte)<<8 | uint16(lowByte)
}

func (cpu *CPUModule) DecodeInstruction(instruction uint16) (a uint8, b uint8, c uint8, d uint8) {
	a = uint8((instruction & 0xF000) >> 12)
	b = uint8((instruction & 0x0F00) >> 8)
	c = uint8((instruction & 0x00F0) >> 4)
	d = uint8(instruction & 0x000F)
	return a, b, c, d
}

func (cpu *CPUModule) ExecuteInstruction(instruction uint16, a uint8, b uint8, c uint8, d uint8) {
	is_pc_modified := false
	switch a {
	case 0x0:

		switch instruction {
		case 0x00E0:
			cpu.Display.ClearScreen()
		case 0x00EE:
			returnAddress, err := cpu.Stack.Pop()
			if err != nil {
				panic("Stack underflow: cannot return from subroutine")
			}
			cpu.PC = returnAddress
		default:
			panic(fmt.Sprintf("Unknown 0x0 opcode: %04X", instruction))
		}

	case 0x1:
		address := instruction & 0x0FFF
		cpu.PC = address
		is_pc_modified = true

	case 0x2:
		address := instruction & 0x0FFF
		cpu.PC = address
		is_pc_modified = true

	case 0x3:
		value := byte(instruction & 0x00FF)
		if cpu.V[b] == value {
			cpu.PC += 4
		}
		is_pc_modified = true

	case 0x4:
		value := byte(instruction & 0x00FF)

		if a != value {
			cpu.PC += 4
		}
		is_pc_modified = true

	case 0x5:
		if cpu.V[b] == cpu.V[c] {
			cpu.PC += 4
		}
		is_pc_modified = true

	case 0x6:
		value := byte(instruction & 0x00FF)
		cpu.V[b] = value

	case 0x7:
		value := byte(instruction & 0x00FF)
		cpu.V[b] += value
	case 0x8:

		switch d {
		case 0x0:
			cpu.V[b] = cpu.V[c]
		case 0x1:
			cpu.V[b] |= cpu.V[c]
		case 0x2:
			cpu.V[b] &= cpu.V[c]
		case 0x3:
			cpu.V[b] ^= cpu.V[c]
		case 0x4:
			sum := uint16(cpu.V[b]) + uint16(cpu.V[c])
			cpu.V[15] = 0
			if sum > 255 {
				cpu.V[15] = 1
			}
			cpu.V[b] = byte(sum & 0xFF)
		case 0x5:
			cpu.V[15] = 0
			if cpu.V[b] > cpu.V[c] {
				cpu.V[15] = 1
			} else {
				cpu.V[15] = 0
			}
			cpu.V[b] -= cpu.V[c]
		case 0x6:
			cpu.V[b] = cpu.V[c]
			cpu.V[b] >>= 1
			cpu.V[15] = cpu.V[c] & 0x1
		case 0x7:
			sub := uint16(cpu.V[c] - cpu.V[b])
			cpu.V[15] = 0
			if sub > 255 {
				cpu.V[15] = 1
			}
			cpu.V[b] = byte(sub & 0xFF)
		case 0xE:
			cpu.V[b] = cpu.V[c]
			cpu.V[b] <<= 1
			cpu.V[15] = (cpu.V[c] & 0x80) >> 7 //might be wrong.. will have to check later
		default:
			panic("Unknown opcode")
		}
	case 0x9:
		if cpu.V[b] != cpu.V[c] {
			cpu.PC += 4
		}
		is_pc_modified = true
	case 0xA:
		value := uint16(instruction & 0x0FFF)
		cpu.Index = value
	case 0xB:
		address := uint16(instruction & 0x0FFF)
		cpu.PC = address + uint16(cpu.V[0])
		is_pc_modified = true
	case 0xC:
		randomValue := rand.Uint32() % 256
		cpu.V[b] = byte(randomValue) & byte(instruction&0x00FF)
	case 0xD:
		x := cpu.V[b]
		y := cpu.V[c]
		height := d

		spriteData := make([]byte, height)
		for i := 0; i < int(height); i++ {
			spriteData[i] = cpu.Memory.MemReadByte(cpu.Index + uint16(i))
		}

		isCollide := cpu.Display.DrawSprite(x, y, spriteData)

		if isCollide {
			cpu.V[15] = 1
		} else {
			cpu.V[15] = 0
		}

	case 0xE:
		switch instruction & 0x00FF {
		case 0x9E:
			if cpu.Keyboard.IsKeyPressed(cpu.V[b]) {
				cpu.PC += 4
			}
			is_pc_modified = true

		case 0xA1:
			if !cpu.Keyboard.IsKeyPressed(cpu.V[b]) {
				cpu.PC += 4
			}
			is_pc_modified = true
		default:
			panic("Unknown opcode")
		}

	case 0xF:
		switch instruction & 0x00FF {
		case 0x07:
			cpu.V[b] = cpu.Timers.DelayTimer
		case 0x0A:
			keyPressed := false
			for i := 0; i < 16; i++ {
				if cpu.Keyboard.IsKeyPressed(byte(i)) {
					cpu.V[b] = byte(i)
					keyPressed = true
					break
				}
			}
			if !keyPressed {
				cpu.PC -= 2
			}
		case 0x15:
			cpu.Timers.DelayTimer = cpu.V[b]
		case 0x18:
			cpu.Timers.SoundTimer = cpu.V[b]
		case 0x1E:
			cpu.Index += uint16(cpu.V[b])
		case 0x29:
			cpu.Index = uint16(cpu.V[b]) * 5
		case 0x33:
			value := cpu.V[b]
			cpu.Memory.MemWriteByte(cpu.Index, value/100)
			cpu.Memory.MemWriteByte(cpu.Index+1, (value%100)/10)
			cpu.Memory.MemWriteByte(cpu.Index+2, value%10)
		case 0x55:
			for i := uint8(0); i <= b; i++ {
				cpu.Memory.MemWriteByte(cpu.Index+uint16(i), cpu.V[i])
			}
		case 0x65:
			for i := uint8(0); i <= b; i++ {
				cpu.V[i] = cpu.Memory.MemReadByte(cpu.Index + uint16(i))
			}
		default:
			panic("Unknown opcode")
		}
	default:
		// Handle unknown opcode
		panic("Unknown opcode")
	}

	if !is_pc_modified {
		cpu.IncrementProgramCounter()
	}

}

func (cpu *CPUModule) IncrementProgramCounter() {
	cpu.PC += 2
}

func (cpu *CPUModule) CPUCycle() {
	instruction := cpu.FetchInstruction()
	fmt.Printf("PC: %04X, Instruction: %04X\n", cpu.PC-2, instruction)
	a, b, c, d := cpu.DecodeInstruction(instruction)
	cpu.ExecuteInstruction(instruction, a, b, c, d)
}

func (cpu *CPUModule) LoadFontset() {

	var fontset = [80]byte{
		// 0
		0xF0, 0x90, 0x90, 0x90, 0xF0,
		// 1
		0x20, 0x60, 0x20, 0x20, 0x70,
		// 2
		0xF0, 0x10, 0xF0, 0x80, 0xF0,
		// 3
		0xF0, 0x10, 0xF0, 0x10, 0xF0,
		// 4
		0x90, 0x90, 0xF0, 0x10, 0x10,
		// 5
		0xF0, 0x80, 0xF0, 0x10, 0xF0,
		// 6
		0xF0, 0x80, 0xF0, 0x90, 0xF0,
		// 7
		0xF0, 0x10, 0x20, 0x40, 0x40,
		// 8
		0xF0, 0x90, 0xF0, 0x90, 0xF0,
		// 9
		0xF0, 0x90, 0xF0, 0x10, 0xF0,
		// A
		0xF0, 0x90, 0xF0, 0x90, 0x90,
		// B
		0xE0, 0x90, 0xE0, 0x90, 0xE0,
		// C
		0xF0, 0x80, 0x80, 0x80, 0xF0,
		// D
		0xE0, 0x90, 0x90, 0x90, 0xE0,
		// E
		0xF0, 0x80, 0xF0, 0x80, 0xF0,
		// F
		0xF0, 0x80, 0xF0, 0x80, 0x80,
	}

	start := 0x50
	for i := 0; i < len(fontset); i++ {
		cpu.Memory.MemWriteByte(uint16(start+i), fontset[i])
	}
}
