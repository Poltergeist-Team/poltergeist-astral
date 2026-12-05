package stellar

import (
	"encoding/base32"
	"fmt"
	"strings"
)

// ValidateAccount validates a Stellar account address.
// It accepts only classic public keys (G... 56 chars) with valid strkey checksum.
// Returns error types for secret keys (S), muxed (M), and invalid addresses.
func ValidateAccount(s string) error {
	s = strings.TrimSpace(s)

	if s == "" {
		return fmt.Errorf("Enter a valid Stellar account address (starts with G).")
	}

	// Check for secret key (S...)
	if strings.HasPrefix(s, "S") {
		return fmt.Errorf("That looks like a secret key. Never share it. Enter a public account address that starts with G.")
	}

	// Check for muxed address (M...)
	if strings.HasPrefix(s, "M") {
		return fmt.Errorf("Muxed addresses are not supported yet; use the underlying G... account.")
	}

	// Check for public key (G...)
	if !strings.HasPrefix(s, "G") {
		return fmt.Errorf("Enter a valid Stellar account address (starts with G).")
	}

	// Check length (56 chars)
	if len(s) != 56 {
		return fmt.Errorf("Enter a valid Stellar account address (starts with G).")
	}

	// Validate base32 and checksum
	if err := validateStrkey(s); err != nil {
		return fmt.Errorf("Enter a valid Stellar account address (starts with G).")
	}

	return nil
}

// validateStrkey validates a Stellar strkey with CRC16-XModem checksum.
func validateStrkey(s string) error {
	// Decode from base32 (Stellar uses RFC4648 base32)
	// Remove check digits (last 8 chars contain 6-bit checksum, 10 bits = 2 chars)
	// Stellar strkey: 56-char encoded = 35 bytes of data + 2 byte checksum
	encoded := s[1:] // Remove prefix
	decoded, err := base32.StdEncoding.DecodeString(encoded + "======") // Pad to multiple of 8
	if err != nil {
		return err
	}

	if len(decoded) < 2 {
		return fmt.Errorf("invalid decoded length")
	}

	// Last 2 bytes are the checksum
	payload := decoded[:len(decoded)-2]
	providedChecksum := decoded[len(decoded)-2:]

	// Calculate checksum over prefix byte + payload
	version := byte(0)
	switch s[0] {
	case 'G':
		version = 0
	case 'S':
		version = 0x80
	case 'M':
		version = 0x30
	default:
		return fmt.Errorf("invalid prefix")
	}

	calculated := crc16XModem(append([]byte{version}, payload...))
	if calculated[0] != providedChecksum[0] || calculated[1] != providedChecksum[1] {
		return fmt.Errorf("invalid checksum")
	}

	return nil
}

// crc16XModem calculates CRC16-XModem checksum.
func crc16XModem(data []byte) []byte {
	crc := uint32(0)
	for _, b := range data {
		crc ^= uint32(b) << 8
		for i := 0; i < 8; i++ {
			crc <<= 1
			if (crc & 0x10000) != 0 {
				crc ^= 0x1021
				crc &= 0xFFFF
			}
		}
	}
	return []byte{byte(crc >> 8), byte(crc & 0xFF)}
}
