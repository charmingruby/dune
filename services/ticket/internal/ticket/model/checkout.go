package model

const (
	Reserved   = "reserved"
	Paid       = "paid"
	Cancelled  = "cancelled"
	Pending    = "pending"
	Registered = "registered"
)

type Payment struct {
	ChargeID   string `json:"charge_id"`
	StateAtPay string `json:"state_at_pay"`
}

type Confirmation struct {
	Status string `json:"status"`
}

// Checkout stores purchase facts; payment is the response snapshot, not billing's current state.
type Checkout struct {
	ID                 string  `db:"id" json:"id"`
	EventID            string  `db:"event_id" json:"event_id"`
	LotID              string  `db:"lot_id" json:"lot_id"`
	CustomerID         string  `db:"customer_id" json:"customer_id"`
	Status             string  `db:"status" json:"status"`
	PriceCents         int64   `db:"price_cents" json:"price_cents"`
	Currency           string  `db:"currency" json:"currency"`
	Code               *string `db:"code" json:"code"`
	ChargeID           *string `db:"charge_id" json:"-"`
	StateAtPay         *string `db:"state_at_pay" json:"-"`
	ConfirmationStatus string  `db:"confirmation_status" json:"-"`
}
