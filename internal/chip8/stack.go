package chip8

import "errors"

type StackModule struct {
	Stack        [16]uint16
	StackPointer uint8
}

func (s *StackModule) Push(value uint16) error {
	if s.StackPointer >= 16 {
		return errors.New("stack overflow: cannot push value, stack is full")
	}
	s.Stack[s.StackPointer] = value
	s.StackPointer = s.StackPointer + 1
	return nil
}

func (s *StackModule) Pop() (uint16, error) {
	if s.StackPointer == 0 {
		return 0, errors.New("stack underflow: cannot pop value, stack is empty")
	}

	s.StackPointer = s.StackPointer - 1
	val := s.Stack[s.StackPointer]
	return val, nil
}

func (s *StackModule) Reset() {
	s.Stack = [16]uint16{}
}
