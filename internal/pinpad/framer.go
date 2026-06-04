package pinpad

import (
	"bytes"
	"fmt"
)

// Control characters matching the Python simulator
const (
	STX byte = 0x02
	ETX byte = 0x03
	ENQ byte = 0x05
	ACK byte = 0x06
	NAK byte = 0x15
)

// Serialize takes a raw byte payload (like command code + TLV data)
// and converts it into the frame: STX + Payload + ETX + LRC
func Serialize(payload []byte) []byte {
	// The Python script calculates LRC over (payload + ETX), NOT including STX.
	var payloadWithEtx bytes.Buffer
	payloadWithEtx.Write(payload)
	payloadWithEtx.WriteByte(ETX)

	lrc := calculateLRC(payloadWithEtx.Bytes())

	var frame bytes.Buffer
	frame.WriteByte(STX)
	frame.Write(payloadWithEtx.Bytes())
	frame.WriteByte(lrc)

	return frame.Bytes()
}

// Deserialize takes raw bytes and extracts the payload.
func Deserialize(rawBytes []byte) ([]byte, error) {
	if len(rawBytes) < 4 {
		return nil, fmt.Errorf("message too short to be valid")
	}

	if rawBytes[0] != STX {
		return nil, fmt.Errorf("invalid start byte, expected STX")
	}

	lrcIndex := len(rawBytes) - 1
	etxIndex := lrcIndex - 1

	if rawBytes[etxIndex] != ETX {
		return nil, fmt.Errorf("invalid end byte, expected ETX")
	}

	// Verify LRC
	expectedLRC := rawBytes[lrcIndex]
	calculatedLRC := calculateLRC(rawBytes[1:lrcIndex]) // calculate over payload + ETX
	
	if expectedLRC != calculatedLRC {
		return nil, fmt.Errorf("checksum failed! expected %x, got %x", expectedLRC, calculatedLRC)
	}

	// Payload is everything between STX and ETX
	return rawBytes[1:etxIndex], nil
}

func calculateLRC(data []byte) byte {
	var lrc byte = 0
	for _, b := range data {
		lrc ^= b
	}
	return lrc
}
