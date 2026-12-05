package stellar

import (
	"fmt"
	"strings"
)

// ValidateAccount validates a Stellar account address.
// It accepts only classic public keys (G... 56 chars).
// For full CRC16 checksum validation, use stellar.go-strkey or similar.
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

	// Check that all characters are valid base32 (A-Z, 2-7)
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !((c >= 'A' && c <= 'Z') || (c >= '2' && c <= '7')) {
			return fmt.Errorf("Enter a valid Stellar account address (starts with G).")
		}
	}

	// For now, accept all well-formed addresses
	// Full strkey validation with CRC16 checksum can be added with go-strkey or similar
	return nil
}

// validateStrkey validates a Stellar strkey with CRC16-XModem checksum.
// This is kept for reference but not currently used.
// For full validation, consider using go-strkey or similar.
func validateStrkey(s string) error {
	// Placeholder for future full checksum validation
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
