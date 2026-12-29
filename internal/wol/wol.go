package wol

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"net"
	"strings"
)

// Send transmits a standard 102-byte Wake-on-LAN magic packet over UDP.
func Send(macStr, broadcastAddr string) error {
	cleanMac := strings.NewReplacer(":", "", "-", "", ".", "").Replace(macStr)
	macBytes, err := hex.DecodeString(cleanMac)
	if err != nil || len(macBytes) != 6 {
		return fmt.Errorf("invalid MAC address: %s", macStr)
	}

	packet := make([]byte, 0, 102)
	packet = append(packet, bytes.Repeat([]byte{0xFF}, 6)...)
	for range 16 {
		packet = append(packet, macBytes...)
	}

	conn, err := net.Dial("udp", broadcastAddr)
	if err != nil {
		return fmt.Errorf("dial udp %s: %w", broadcastAddr, err)
	}
	defer conn.Close()

	if _, err := conn.Write(packet); err != nil {
		return fmt.Errorf("write magic packet: %w", err)
	}
	return nil
}
