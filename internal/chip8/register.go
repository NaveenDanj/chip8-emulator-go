package chip8

type RegisterModule struct {
	V          [16]byte
	Index      uint16
	PC         uint16
	SP         uint8
	DelayTimer byte
	SoundTimer byte
}
