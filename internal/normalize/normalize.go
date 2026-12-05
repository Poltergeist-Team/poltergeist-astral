package normalize

import (
	"sort"
	"strconv"

	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
)

// Normalize transforms Horizon operations into normalized events.
// Returns events (sorted by time), count scanned, and optional error.
func Normalize(ops []horizon.Operation) []Event {
	var events []Event

	for _, op := range ops {
		status := "ok"
		if !op.TransactionSuccessful {
			status = "failed"
		}

		switch op.Type {
		case "payment":
			asset := "XLM"
			if op.AssetType != "native" {
				asset = op.AssetCode + ":" + op.AssetIssuer
			}
			events = append(events, Event{
				Time:   op.CreatedAt,
				Src:    op.From,
				Dst:    op.To,
				Action: "payment",
				Asset:  asset,
				Amount: op.Amount,
				Status: status,
				TxHash: op.TransactionHash,
			})

		case "create_account":
			events = append(events, Event{
				Time:   op.CreatedAt,
				Src:    op.Funder,
				Dst:    op.Account,
				Action: "create_account",
				Asset:  "XLM",
				Amount: op.StartingBalance,
				Status: status,
				TxHash: op.TransactionHash,
			})

		case "path_payment_strict_send", "path_payment_strict_receive":
			asset := "XLM"
			if op.AssetType != "native" {
				asset = op.AssetCode + ":" + op.AssetIssuer
			}
			events = append(events, Event{
				Time:   op.CreatedAt,
				Src:    op.From,
				Dst:    op.To,
				Action: "path_payment",
				Asset:  asset,
				Amount: op.Amount,
				Status: status,
				TxHash: op.TransactionHash,
			})

			// Other types are ignored (not counted in events)
		}
	}

	// Sort by time ascending
	sort.Slice(events, func(i, j int) bool {
		return events[i].Time.Before(events[j].Time)
	})

	return events
}

// GetAssetAmount safely parses amount string to float64.
func GetAssetAmount(amount string) float64 {
	val, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return 0
	}
	return val
}
