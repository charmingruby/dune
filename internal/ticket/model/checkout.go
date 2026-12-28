package model

const (
	Reserved   = "reserved"
	Paid       = "paid"
	Cancelled  = "cancelled"
	Pending    = "pending"
	Registered = "registered"
)

// Checkout stores purchase facts; payment is the response snapshot, not billing's current state.
type Checkout struct {
	Code               *string `db:"code"`
	ChargeID           *string `db:"charge_id"`
	StateAtPay         *string `db:"state_at_pay"`
	ID                 string  `db:"id"`
	EventID            string  `db:"event_id"`
	LotID              string  `db:"lot_id"`
	CustomerID         string  `db:"customer_id"`
	Status             string  `db:"status"`
	Currency           string  `db:"currency"`
	ConfirmationStatus string  `db:"confirmation_status"`
	PriceCents         int64   `db:"price_cents"`
}
