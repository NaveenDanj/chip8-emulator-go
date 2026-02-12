package chip8

import "errors"

type StackModule struct {
	Stack [16]uint16
}

func (s *StackModule) Push(value uint16, pointer *uint8) error {
	if *pointer >= 16 {
		return errors.New("stack overflow: cannot push value, stack is full")
	}
	s.Stack[*pointer] = value
	*pointer = *pointer + 1
	return nil
}

func (s *StackModule) Pop(pointer *byte) (uint16, error) {
	if *pointer == 0 {
		return 0, errors.New("stack underflow: cannot pop value, stack is empty")
	}

	*pointer = *pointer - 1
	val := s.Stack[*pointer]
	return val, nil
}

func (s *StackModule) Reset() {
	s.Stack = [16]uint16{}
}
