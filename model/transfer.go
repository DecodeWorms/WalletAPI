package model

import (
	"github.com/google/uuid"
	"time"
)

type Transfer struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	Reference      string     `json:"reference" db:"reference"`
	FromWalletID   uuid.UUID  `json:"from_wallet_id" db:"from_wallet_id"`
	ToWalletID     uuid.UUID  `json:"to_wallet_id" db:"to_wallet_id"`
	RecipientName  string     `json:"recipient_name" db:"recipient_name"`
	RecipientEmail string     `json:"recipient_email" db:"recipient_email"`
	Amount         int        `json:"amount" db:"amount"`
	Currency       string     `json:"currency" db:"currency"`
	Status         string     `json:"status" db:"status"` //("INITIATED", "PROCESSING", "DELIVERED", "FAILED")
	InitiatedAt    time.Time  `json:"initiated_at" db:"initiated_at"`
	ProcessingAt   *time.Time `json:"processing_at" db:"processing_at"`
	DeliveredAt    *time.Time `json:"delivered_at" db:"delivered_at"`
}
