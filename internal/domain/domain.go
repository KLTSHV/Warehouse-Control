package domain

import "time"

type Item struct {
	ID         string    `json:"id"`
	SKU        string    `json:"sku"`
	Name       string    `json:"name"`
	Quantity   int       `json:"quantity"`
	Location   string    `json:"location"`
	PriceCents int64     `json:"price_rubles"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type HistoryRow struct {
	ID        int64     `json:"id"`
	ItemID    string    `json:"item_id"`
	Action    string    `json:"action"` // INSERT|UPDATE|DELETE
	ChangedAt time.Time `json:"changed_at"`
	ChangedBy string    `json:"changed_by"` // actor
	OldData   any       `json:"old_data"`
	NewData   any       `json:"new_data"`
}
