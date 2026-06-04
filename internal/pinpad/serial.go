package pinpad

import (
	"fmt"
	"time"

	"go.bug.st/serial"
	"go.uber.org/zap"

	"github.com/gauthambinu/pos-transport/internal/utils"
)

type SerialPinPad struct {
	port    serial.Port
	retries int 
}

func Connect(portName string) (*SerialPinPad, error) {
	utils.Log.Info("Attempting to connect to PinPad", zap.String("port", portName), zap.Int("baud", 115200))

	mode := &serial.Mode{
		BaudRate: 115200,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	}

	port, err := serial.Open(portName, mode)
	if err != nil {
		return nil, fmt.Errorf("failed to open serial port %s: %w", portName, err)
	}

	if err := port.SetReadTimeout(5 * time.Second); err != nil {
		port.Close()
		return nil, fmt.Errorf("failed to set read timeout: %w", err)
	}

	utils.Log.Info("Successfully connected to PinPad", zap.String("port", portName))

	return &SerialPinPad{
		port:    port,
		retries: 3,
	}, nil
}

func (s *SerialPinPad) Wakeup() error {
	for attempt := 1; attempt <= s.retries; attempt++ {
		utils.Log.Debug("ENQ attempt", zap.Int("attempt", attempt), zap.Int("max_retries", s.retries))

		if err := s.WriteRaw([]byte{ENQ}); err != nil {
			return fmt.Errorf("failed to send ENQ: %w", err)
		}

		resp, err := s.ReadRaw(1)
		if err != nil {
			utils.Log.Warn("ENQ attempt failed", zap.Int("attempt", attempt), zap.Error(err))
			time.Sleep(1 * time.Second) 
			continue
		}

		if len(resp) == 0 {
			utils.Log.Warn("ENQ attempt timeout (no response)", zap.Int("attempt", attempt))
			time.Sleep(1 * time.Second)
			continue
		}

		if resp[0] == ACK {
			utils.Log.Info("PinPad is awake (ACK received)")
			return nil
		} else if resp[0] == NAK {
			utils.Log.Warn("PinPad sent NAK (busy?)", zap.Int("attempt", attempt))
			time.Sleep(1 * time.Second)
			continue
		} else {
			utils.Log.Warn("Unexpected response to ENQ", zap.String("response", fmt.Sprintf("%X", resp[0])))
		}
	}

	return fmt.Errorf("pinpad did not respond after %d ENQ attempts", s.retries)
}

func (s *SerialPinPad) SendCommand(payload []byte) error {
	if err := s.Wakeup(); err != nil {
		return fmt.Errorf("handshake failed: %w", err)
	}

	frame := Serialize(payload)
	utils.Log.Info("Sending Frame", zap.String("hex", fmt.Sprintf("%X", frame)))

	if _, err := s.port.Write(frame); err != nil {
		return fmt.Errorf("failed to write frame: %w", err)
	}

	resp, err := s.ReadRaw(1)
	if err != nil {
		return fmt.Errorf("no ACK/NAK received: %w", err)
	}

	if len(resp) == 0 {
		return fmt.Errorf("pinpad did not acknowledge the frame (timeout)")
	}

	switch resp[0] {
	case ACK:
		utils.Log.Info("PinPad acknowledged the frame (ACK)")
		return nil
	case NAK:
		return fmt.Errorf("pinpad rejected the frame (NAK) — possible checksum error")
	default:
		return fmt.Errorf("unexpected response after frame: %X", resp[0])
	}
}

func (s *SerialPinPad) ReadResponse() ([]byte, error) {
	var buffer []byte

	for {
		b, err := s.ReadRaw(1)
		if err != nil {
			return nil, fmt.Errorf("failed waiting for STX: %w", err)
		}
		if len(b) == 0 {
			return nil, fmt.Errorf("timeout waiting for response from PinPad")
		}
		if b[0] == STX {
			buffer = append(buffer, STX)
			break
		}
	}

	for {
		b, err := s.ReadRaw(1)
		if err != nil {
			return nil, fmt.Errorf("failed reading response body: %w", err)
		}
		if len(b) == 0 {
			return nil, fmt.Errorf("timeout mid-response (never received ETX)")
		}
		buffer = append(buffer, b[0])
		if b[0] == ETX {
			break
		}
	}

	lrc, err := s.ReadRaw(1)
	if err != nil || len(lrc) == 0 {
		return nil, fmt.Errorf("failed reading LRC checksum byte")
	}
	buffer = append(buffer, lrc[0])

	utils.Log.Info("Received Frame", zap.String("hex", fmt.Sprintf("%X", buffer)))

	payload, err := Deserialize(buffer)
	if err != nil {
		s.WriteRaw([]byte{NAK})
		return nil, fmt.Errorf("response validation failed: %w", err)
	}

	s.WriteRaw([]byte{ACK})
	utils.Log.Info("Sent ACK for response")

	return payload, nil
}

func (s *SerialPinPad) WriteRaw(data []byte) error {
	_, err := s.port.Write(data)
	return err
}

func (s *SerialPinPad) ReadRaw(size int) ([]byte, error) {
	buf := make([]byte, size)

	readCount := 0
	for readCount < size {
		n, err := s.port.Read(buf[readCount:])
		if err != nil {
			return nil, err
		}
		if n == 0 {
			break 
		}
		readCount += n
	}

	return buf[:readCount], nil
}

func (s *SerialPinPad) SendFramed(payload []byte) error {
	frame := Serialize(payload)
	utils.Log.Info("Sending Frame directly", zap.String("hex", fmt.Sprintf("%X", frame)))
	_, err := s.port.Write(frame)
	return err
}

func (s *SerialPinPad) Close() error {
	utils.Log.Info("Closing PinPad serial connection")
	return s.port.Close()
}
