package normalize

import "time"

// Event represents a normalized operation event.
type Event struct {
	Time   time.Time
	Src    string // source account
	Dst    string // destination account
	Action string // payment, create_account, path_payment
	Asset  string // XLM or CODE:ISSUER
	Amount string // decimal string
	Status string // ok or failed
	TxHash string // transaction hash
}
