package chip8

type MemoryModule struct {
	Memory [4096]byte
}

func NewMemoryModule() *MemoryModule {
	return &MemoryModule{}
}

func (m *MemoryModule) MemReadByte(address uint16) byte {
	return m.Memory[address]
}

func (m *MemoryModule) MemWriteByte(address uint16, value byte) error {
	m.Memory[address] = value
	return nil
}

func (m *MemoryModule) MemReset() {
	m.Memory = [4096]byte{}
}

func (m *MemoryModule) MemLoadROM(romData []byte) {
	for i, b := range romData {
		m.Memory[uint16(i)] = b
	}
}
