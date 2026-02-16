package chip8

import "time"

type TimerModule struct {
	DelayTimer byte
	SoundTimer byte
}

func NewTimerModule() *TimerModule {
	return &TimerModule{}
}

func (c *TimerModule) StartTimers() {
	ticker := time.NewTicker(time.Second / 60)

	for range ticker.C {
		if c.DelayTimer > 0 {
			c.DelayTimer--
		}

		if c.SoundTimer > 0 {
			c.SoundTimer--
			// play the beep sound untul sound timer is greater than 0
			// will do the sounds later
		}
	}
}
