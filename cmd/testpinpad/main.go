package main

import (
	"encoding/hex"
	"log"

	"github.com/gauthambinu/pos-transport/internal/pinpad"
)

func main() {
	// The simulator is on COM9, so we connect our Go code to COM8
	portName := "COM8"

	pad, err := pinpad.Connect(portName)
	if err != nil {
		log.Fatalf("❌ Failed to connect to %s. Ensure your Virtual COM Port pair (COM8<->COM9) is running: %v", portName, err)
	}
	defer pad.Close()

	// 1. Send ENQ to wake up the pinpad
	log.Println("📤 Sending ENQ to wake pinpad...")
	err = pad.WriteRaw([]byte{pinpad.ENQ})
	if err != nil {
		log.Fatalf("❌ Failed to send ENQ: %v", err)
	}

	// Wait for ACK
	resp, err := pad.ReadRaw(1)
	if err != nil || len(resp) == 0 {
		log.Fatalf("❌ Failed to read ACK: %v", err)
	}
	if resp[0] == pinpad.ACK {
		log.Println("✅ Received ACK from pinpad. Awake!")
	} else {
		log.Fatalf("❌ Expected ACK (0x06), got: %X", resp[0])
	}

	// 2. Prepare Step 1 Payload (C50 Command) exactly like the python script
	log.Println("📤 Preparing C50 Command...")
	
	commandCode := []byte("C50") // 3 bytes
	
	// Decode the TLV hex string from the python script
	tlvHex := "C10130C103260507C103135705C10107C104000002EE"
	tlvData, _ := hex.DecodeString(tlvHex)
	
	// Calculate the 2-byte length of the TLV data
	length := len(tlvData)
	lengthBytes := []byte{byte(length >> 8), byte(length & 0xFF)} // Big endian

	// Combine into final payload: Command + Length + TLV
	var payload []byte
	payload = append(payload, commandCode...)
	payload = append(payload, lengthBytes...)
	payload = append(payload, tlvData...)

	// 3. Send the Framed Message
	log.Println("📤 Sending Framed C50 Message...")
	if err := pad.SendFramed(payload); err != nil {
		log.Fatalf("❌ Failed to send C50: %v", err)
	}

	// 4. Wait for ACK from the C50 command
	ack2, err := pad.ReadRaw(1)
	if err != nil || len(ack2) == 0 {
		log.Fatalf("❌ Failed to read ACK for C50: %v", err)
	}
	if ack2[0] == pinpad.ACK {
		log.Println("✅ Received ACK for C50!")
	} else {
		log.Fatalf("❌ Expected ACK for C50, got: %X", ack2[0])
	}

	log.Println("🎉 Go service successfully completed the handshake and C50 frame send to the Python simulator!")
}
