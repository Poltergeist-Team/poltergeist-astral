package normalize

import (
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
)

func TestNormalizePayment(t *testing.T) {
	tests := []struct {
		name string
		ops  []horizon.Operation
		want []Event
	}{
		{
			name: "single payment native",
			ops: []horizon.Operation{
				{
					ID:                    "op1",
					Type:                  "payment",
					CreatedAt:             time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
					TransactionHash:       "hash1",
					TransactionSuccessful: true,
					SourceAccount:         "GABC",
					From:                  "GABC",
					To:                    "GXYZ",
					AssetType:             "native",
					Amount:                "100.5",
				},
			},
			want: []Event{
				{
					Time:   time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
					Src:    "GABC",
					Dst:    "GXYZ",
					Action: "payment",
					Asset:  "XLM",
					Amount: "100.5",
					Status: "ok",
					TxHash: "hash1",
				},
			},
		},
		{
			name: "payment with custom asset",
			ops: []horizon.Operation{
				{
					ID:                    "op1",
					Type:                  "payment",
					CreatedAt:             time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
					TransactionHash:       "hash1",
					TransactionSuccessful: true,
					SourceAccount:         "GABC",
					From:                  "GABC",
					To:                    "GXYZ",
					AssetType:             "credit_alphanum4",
					AssetCode:             "USDC",
					AssetIssuer:           "GISSUER123",
					Amount:                "50.25",
				},
			},
			want: []Event{
				{
					Time:   time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
					Src:    "GABC",
					Dst:    "GXYZ",
					Action: "payment",
					Asset:  "USDC:GISSUER123",
					Amount: "50.25",
					Status: "ok",
					TxHash: "hash1",
				},
			},
		},
		{
			name: "failed payment",
			ops: []horizon.Operation{
				{
					ID:                    "op1",
					Type:                  "payment",
					CreatedAt:             time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
					TransactionHash:       "hash1",
					TransactionSuccessful: false,
					SourceAccount:         "GABC",
					From:                  "GABC",
					To:                    "GXYZ",
					AssetType:             "native",
					Amount:                "100",
				},
			},
			want: []Event{
				{
					Time:   time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
					Src:    "GABC",
					Dst:    "GXYZ",
					Action: "payment",
					Asset:  "XLM",
					Amount: "100",
					Status: "failed",
					TxHash: "hash1",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events := Normalize(tt.ops)
			if len(events) != len(tt.want) {
				t.Fatalf("got %d events, want %d", len(events), len(tt.want))
			}
			for i, event := range events {
				if event != tt.want[i] {
					t.Errorf("event %d: got %+v, want %+v", i, event, tt.want[i])
				}
			}
		})
	}
}

func TestNormalizeCreateAccount(t *testing.T) {
	ops := []horizon.Operation{
		{
			ID:                    "op1",
			Type:                  "create_account",
			CreatedAt:             time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
			TransactionHash:       "hash1",
			TransactionSuccessful: true,
			SourceAccount:         "GFUNDER",
			Funder:                "GFUNDER",
			Account:               "GNEW",
			StartingBalance:       "2",
		},
	}

	events := Normalize(ops)
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}

	event := events[0]
	if event.Action != "create_account" || event.Src != "GFUNDER" || event.Dst != "GNEW" || event.Amount != "2" {
		t.Errorf("got %+v", event)
	}
}

func TestNormalizePathPayment(t *testing.T) {
	ops := []horizon.Operation{
		{
			ID:                    "op1",
			Type:                  "path_payment_strict_send",
			CreatedAt:             time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
			TransactionHash:       "hash1",
			TransactionSuccessful: true,
			SourceAccount:         "GABC",
			From:                  "GABC",
			To:                    "GXYZ",
			AssetType:             "native",
			Amount:                "100",
		},
	}

	events := Normalize(ops)
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}

	event := events[0]
	if event.Action != "path_payment" {
		t.Errorf("action: got %q, want 'path_payment'", event.Action)
	}
}

func TestNormalizeSorting(t *testing.T) {
	ops := []horizon.Operation{
		{
			ID:        "op3",
			Type:      "payment",
			CreatedAt: time.Date(2026, 1, 1, 12, 2, 0, 0, time.UTC),
			From:      "GABC",
			To:        "GXYZ",
		},
		{
			ID:        "op1",
			Type:      "payment",
			CreatedAt: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
			From:      "GABC",
			To:        "GXYZ",
		},
		{
			ID:        "op2",
			Type:      "payment",
			CreatedAt: time.Date(2026, 1, 1, 12, 1, 0, 0, time.UTC),
			From:      "GABC",
			To:        "GXYZ",
		},
	}

	events := Normalize(ops)
	if len(events) != 3 {
		t.Fatalf("got %d events, want 3", len(events))
	}

	if events[0].Time.Hour() != 12 || events[0].Time.Minute() != 0 {
		t.Errorf("event 0 time: got %v", events[0].Time)
	}
	if events[1].Time.Minute() != 1 {
		t.Errorf("event 1 time: got %v", events[1].Time)
	}
	if events[2].Time.Minute() != 2 {
		t.Errorf("event 2 time: got %v", events[2].Time)
	}
}

func TestNormalizeUnknownType(t *testing.T) {
	ops := []horizon.Operation{
		{
			ID:        "op1",
			Type:      "unknown_type",
			CreatedAt: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
		},
		{
			ID:        "op2",
			Type:      "payment",
			CreatedAt: time.Date(2026, 1, 1, 12, 1, 0, 0, time.UTC),
			From:      "GABC",
			To:        "GXYZ",
		},
	}

	events := Normalize(ops)
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1 (unknown type should be skipped)", len(events))
	}
	if events[0].Action != "payment" {
		t.Errorf("action: got %q, want 'payment'", events[0].Action)
	}
}
