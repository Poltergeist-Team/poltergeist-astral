package horizon

import "time"

// Operation represents a Stellar operation from Horizon.
type Operation struct {
	ID                    string    `json:"id"`
	Type                  string    `json:"type"`
	CreatedAt             time.Time `json:"created_at"`
	TransactionHash       string    `json:"transaction_hash"`
	TransactionSuccessful bool      `json:"transaction_successful"`
	SourceAccount         string    `json:"source_account"`

	// Payment fields
	From        string `json:"from"`
	To          string `json:"to"`
	AssetType   string `json:"asset_type"`
	AssetCode   string `json:"asset_code"`
	AssetIssuer string `json:"asset_issuer"`
	Amount      string `json:"amount"`

	// CreateAccount fields
	Funder          string `json:"funder"`
	Account         string `json:"account"`
	StartingBalance string `json:"starting_balance"`
}

// OperationsResponse represents the Horizon operations response.
type OperationsResponse struct {
	Embedded struct {
		Records []Operation `json:"records"`
	} `json:"_embedded"`
	Links struct {
		Next struct {
			Href string `json:"href"`
		} `json:"next"`
	} `json:"_links"`
}
