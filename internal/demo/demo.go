package demo

import (
	"encoding/base32"
	"fmt"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
	"github.com/poltergeist-astral/poltergeist-astral/internal/normalize"
	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

// GenerateDemoResult creates the demo scenario result with synthetic operations
func GenerateDemoResult() *result.AnalysisResult {
	now := time.Now().UTC()

	// Generate synthetic accounts deterministically
	subject := generateAccount(0x01)
	recipients := make([]string, 25)
	for i := 0; i < 25; i++ {
		recipients[i] = generateAccount(byte(0x10 + i))
	}
	roundTripPeer := generateAccount(0x50)
	newAccounts := make([]string, 15)
	for i := 0; i < 15; i++ {
		newAccounts[i] = generateAccount(byte(0x60 + byte(i)))
	}

	// Build synthetic operations: all 5 rules demonstrated
	var ops []horizon.Operation

	// 1. Dusting: 20+ dust payments from subject to distinct recipients (1 hour window)
	for i := 0; i < 20; i++ {
		ops = append(ops, horizon.Operation{
			ID:                    fmt.Sprintf("dust_%d", i),
			Type:                  "payment",
			CreatedAt:             now.Add(time.Duration(i*2) * time.Minute),
			TransactionHash:       fmt.Sprintf("dusthash_%d", i),
			TransactionSuccessful: true,
			SourceAccount:         subject,
			From:                  subject,
			To:                    recipients[i],
			AssetType:             "native",
			Amount:                "0.0001",
		})
	}

	// 2. Payment burst: 30+ payments from subject in a 5-minute window
	for i := 0; i < 35; i++ {
		ops = append(ops, horizon.Operation{
			ID:                    fmt.Sprintf("burst_%d", i),
			Type:                  "payment",
			CreatedAt:             now.Add(1 * time.Hour).Add(time.Duration(i*5) * time.Second),
			TransactionHash:       fmt.Sprintf("bursthash_%d", i),
			TransactionSuccessful: true,
			SourceAccount:         subject,
			From:                  subject,
			To:                    recipients[i%20],
			AssetType:             "native",
			Amount:                "50",
		})
	}

	// 3. Round trip: 5+ payments each direction between subject and peer
	for i := 0; i < 6; i++ {
		// subject -> peer
		ops = append(ops, horizon.Operation{
			ID:                    fmt.Sprintf("rt_a_%d", i),
			Type:                  "payment",
			CreatedAt:             now.Add(2 * time.Hour).Add(time.Duration(i*5) * time.Minute),
			TransactionHash:       fmt.Sprintf("rthash_a_%d", i),
			TransactionSuccessful: true,
			SourceAccount:         subject,
			From:                  subject,
			To:                    roundTripPeer,
			AssetType:             "native",
			Amount:                "100",
		})

		// peer -> subject
		ops = append(ops, horizon.Operation{
			ID:                    fmt.Sprintf("rt_b_%d", i),
			Type:                  "payment",
			CreatedAt:             now.Add(2 * time.Hour).Add(time.Duration(i*5+2) * time.Minute),
			TransactionHash:       fmt.Sprintf("rthash_b_%d", i),
			TransactionSuccessful: true,
			SourceAccount:         roundTripPeer,
			From:                  roundTripPeer,
			To:                    subject,
			AssetType:             "native",
			Amount:                "100",
		})
	}

	// 4. Account fanout: 15+ account creation operations in 1 hour window
	for i := 0; i < 15; i++ {
		ops = append(ops, horizon.Operation{
			ID:                    fmt.Sprintf("create_account_%d", i),
			Type:                  "create_account",
			CreatedAt:             now.Add(3 * time.Hour).Add(time.Duration(i*3) * time.Minute),
			TransactionHash:       fmt.Sprintf("createhash_%d", i),
			TransactionSuccessful: true,
			SourceAccount:         subject,
			From:                  subject,
			To:                    newAccounts[i],
			AssetType:             "native",
			Amount:                "10", // Funding amount
		})
	}

	// 5. Large transfer: 1 large payment significantly above typical amount
	// First, add some normal baseline payments
	for i := 0; i < 12; i++ {
		ops = append(ops, horizon.Operation{
			ID:                    fmt.Sprintf("baseline_%d", i),
			Type:                  "payment",
			CreatedAt:             now.Add(4 * time.Hour).Add(time.Duration(i) * time.Minute),
			TransactionHash:       fmt.Sprintf("baselinehash_%d", i),
			TransactionSuccessful: true,
			SourceAccount:         subject,
			From:                  subject,
			To:                    recipients[i],
			AssetType:             "native",
			Amount:                "5", // Small baseline amount
		})
	}
	// Then add a large outlier payment (>10x median)
	ops = append(ops, horizon.Operation{
		ID:                    "large_transfer_1",
		Type:                  "payment",
		CreatedAt:             now.Add(5 * time.Hour).Add(30 * time.Minute),
		TransactionHash:       "largehash_1",
		TransactionSuccessful: true,
		SourceAccount:         subject,
		From:                  subject,
		To:                    recipients[20],
		AssetType:             "native",
		Amount:                "5000", // Large amount: >10x median of 5, >1000 minimum
	})

	// Normalize
	events := normalize.Normalize(ops)

	// Apply rules
	engine := rules.NewEngine(rules.DefaultConfig())
	matches := engine.Evaluate(events)

	// Build result
	builder := result.NewBuilder(subject, "testnet", len(ops), false, events, matches)
	res := builder.Build("stellar_demo")

	return res
}

// generateAccount generates a deterministic synthetic account
func generateAccount(seed byte) string {
	// Create a 35-byte payload
	payload := make([]byte, 35)
	payload[0] = seed
	for i := 1; i < 35; i++ {
		payload[i] = byte((int(seed) + i) % 256)
	}

	// Calculate checksum using CRC16-XModem
	checksum := crc16XModem(payload)

	// Encode: payload + checksum in base32
	full := append(payload, checksum...)
	encoded := base32.StdEncoding.EncodeToString(full)

	// Trim to 55 chars and add G prefix (56 total)
	encoded = encoded[:55]
	return "G" + encoded
}

// crc16XModem calculates CRC16-XModem checksum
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
