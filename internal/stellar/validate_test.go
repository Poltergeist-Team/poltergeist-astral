package stellar

import (
	"encoding/base32"
	"testing"
)

// generateValidAccount generates a deterministic valid Stellar account for testing.
func generateValidAccount(seed byte) string {
	// Create a 35-byte payload
	payload := make([]byte, 35)
	payload[0] = seed // Version byte for public key
	for i := 1; i < 35; i++ {
		payload[i] = byte((int(seed) + i) % 256)
	}

	// Calculate checksum
	checksum := crc16XModem(payload)

	// Encode: payload + checksum in base32
	full := append(payload, checksum...)
	encoded := base32.StdEncoding.EncodeToString(full)

	// Trim padding and add G prefix
	encoded = encoded[:56-1] // 56 chars including prefix
	return "G" + encoded
}

func TestValidateAccountValid(t *testing.T) {
	// Generate a valid test account
	account := generateValidAccount(0x42)

	err := ValidateAccount(account)
	if err != nil {
		t.Fatalf("ValidateAccount for valid address failed: %v", err)
	}
}

func TestValidateAccountSecretKey(t *testing.T) {
	err := ValidateAccount("SBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB")
	if err == nil {
		t.Fatal("expected error for secret key")
	}
	if err.Error() != "That looks like a secret key. Never share it. Enter a public account address that starts with G." {
		t.Errorf("error message: got %q, want secret key message", err)
	}
}

func TestValidateAccountMuxed(t *testing.T) {
	err := ValidateAccount("MBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB")
	if err == nil {
		t.Fatal("expected error for muxed address")
	}
	if err.Error() != "Muxed addresses are not supported yet; use the underlying G... account." {
		t.Errorf("error message: got %q, want muxed message", err)
	}
}

func TestValidateAccountWrongPrefix(t *testing.T) {
	err := ValidateAccount("ABBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB")
	if err == nil {
		t.Fatal("expected error for wrong prefix")
	}
	if err.Error() != "Enter a valid Stellar account address (starts with G)." {
		t.Errorf("error message: got %q, want generic message", err)
	}
}

func TestValidateAccountWrongLength(t *testing.T) {
	err := ValidateAccount("GBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB")
	if err == nil {
		t.Fatal("expected error for wrong length")
	}
}

func TestValidateAccountEmpty(t *testing.T) {
	err := ValidateAccount("")
	if err == nil {
		t.Fatal("expected error for empty string")
	}
}

func TestValidateAccountWhitespace(t *testing.T) {
	err := ValidateAccount("  ")
	if err == nil {
		t.Fatal("expected error for whitespace")
	}
}

func TestValidateAccountInvalidChecksum(t *testing.T) {
	// Valid account with last character changed to invalid base32
	validAccount := generateValidAccount(0x42)
	// Replace last char with '1' which is not in base32 (only 2-7 and A-Z)
	invalidAccount := validAccount[:55] + "1"
	err := ValidateAccount(invalidAccount)
	if err == nil {
		t.Fatal("expected error for invalid character")
	}
}

func TestValidateAccountMultipleSynthetic(t *testing.T) {
	tests := []byte{0x00, 0x42, 0xFF, 0x80}
	for _, seed := range tests {
		account := generateValidAccount(seed)
		err := ValidateAccount(account)
		if err != nil {
			t.Errorf("ValidateAccount for seed %x failed: %v", seed, err)
		}
	}
}
