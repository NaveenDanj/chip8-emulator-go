package chip8

type CPUModule struct {
	V          [16]byte
	Index      uint16
	PC         uint16
	Stack      StackModule
	DelayTimer byte
	SoundTimer byte
	Memory     *MemoryModule
}

func (cpu *CPUModule) FetchInstruction() uint16 {
	highByte := cpu.Memory.MemReadByte(cpu.PC)
	lowByte := cpu.Memory.MemReadByte(cpu.PC + 1)
	cpu.PC += 2
	return uint16(highByte)<<8 | uint16(lowByte)
}

func (cpu *CPUModule) DecodeInstruction(instruction uint16) (opcode uint16, a uint8, b uint8, c uint8, d uint8) {
	opcode = instruction
	a = uint8((instruction & 0xF000) >> 12)
	b = uint8((instruction & 0x0F00) >> 8)
	c = uint8((instruction & 0x00F0) >> 4)
	d = uint8(instruction & 0x000F)
	return opcode, a, b, c, d
}
