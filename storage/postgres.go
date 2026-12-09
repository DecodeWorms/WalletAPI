package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"time"
	"wallet-api/model"
)

type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore(ctx context.Context, dbUrl string) (*PostgresStore, error) {
	// Scope the context to database handshake and ctx is an application scope
	initCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(dbUrl)
	if err != nil {
		return nil, fmt.Errorf("unable to Parse the connection string %v", err)
	}

	// Config database request connection
	cfg.MaxConns = 25
	cfg.MinConns = 5
	cfg.MaxConnLifetime = 1 * time.Hour

	pool, err := pgxpool.NewWithConfig(initCtx, cfg)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to the database %v", err)
	}

	// Ping the database
	if err := pool.Ping(initCtx); err != nil {
		return nil, fmt.Errorf("database ping failed %v", err)
	}
	log.Println("Connected to the database successfully")
	store := &PostgresStore{
		db: pool,
	}
	if err := store.EnsureSchema(ctx); err != nil {
		return nil, err
	}
	return store, nil
}

// TransactionExists checks if a reference ID is already in the ledger
func (s *PostgresStore) TransactionExists(ctx context.Context, reference string) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM transactions WHERE reference=$1)"

	var exists bool
	err := s.db.QueryRow(ctx, query, reference).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

// GetWalletByID fetches a wallet
func (s *PostgresStore) GetWalletByID(ctx context.Context, walletID uuid.UUID) (*model.Wallet, error) {
	// YOUR TURN: Write the SQL query logic here!
	query := "SELECT id, user_id, balance ,  currency , created_at ,updated_at FROM wallets WHERE id=$1"
	var result model.Wallet
	r := s.db.QueryRow(ctx, query, walletID)
	err := r.Scan(&result.ID, &result.UserID, &result.Balance, &result.Currency, &result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &result, err
}

func (s *PostgresStore) CreateWallet(ctx context.Context, data model.Wallet) error {
	query := "INSERT INTO wallets(id, user_id,balance, currency,created_at,updated_at)" +
		"VALUES($1,$2,$3,$4,$5,$6)"
	_, err := s.db.Exec(ctx, query, data.ID, data.UserID, data.Balance, data.Currency, data.CreatedAt, data.UpdatedAt)
	if err != nil {
		return err
	}
	return nil
}

// ExecuteTransfer handles the ACID database transaction with Row-Level Locks
func (s *PostgresStore) ExecuteTransfer(ctx context.Context, fromWalletID, toWalletID uuid.UUID, amount int, recipientName, recipientEmail, reference string) error {
	// 1. Begin the transaction
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}

	// If anything fails, this guarantees the transaction rolls back safely!
	defer tx.Rollback(ctx)
	/*Before locking user wallets for transfer, we need to lock walletID with the lesser length
	first
	*/

	var fromBalance int
	var toBalance int
	// 2.  Lock both sender and receiver wallet base on the wallet ID length
	if fromWalletID.String() < toWalletID.String() {
		// Lock the Sender's Wallet so nobody else can touch it (FOR UPDATE)
		err = tx.QueryRow(ctx, "SELECT balance FROM wallets WHERE id=$1 FOR UPDATE", fromWalletID).Scan(&fromBalance)
		if err != nil {
			return fmt.Errorf("failed to lock sender wallet: %w", err)
		}
		// Lock the Receiver's Wallet (FOR UPDATE)
		err = tx.QueryRow(ctx, "SELECT balance FROM wallets WHERE id=$1 FOR UPDATE", toWalletID).Scan(&toBalance)
		if err != nil {
			return fmt.Errorf("failed to lock receiver wallet: %w", err)
		}
	} else {
		// Lock the Receiver's Wallet (FOR UPDATE)
		err = tx.QueryRow(ctx, "SELECT balance FROM wallets WHERE id=$1 FOR UPDATE", toWalletID).Scan(&toBalance)
		if err != nil {
			return fmt.Errorf("failed to lock receiver wallet: %w", err)
		}

		// Lock the Sender's Wallet so nobody else can touch it (FOR UPDATE)
		err = tx.QueryRow(ctx, "SELECT balance FROM wallets WHERE id=$1 FOR UPDATE", fromWalletID).Scan(&fromBalance)
		if err != nil {
			return fmt.Errorf("failed to lock sender wallet: %w", err)
		}
	}

	// Validate the sender account is eligible to send money out
	frmRes, err := subCheck(fromBalance, amount)
	if err != nil {
		return err
	}

	// Ensure the receiver amount does not crash our system when it receives the fund
	subRes, err := addCheck(toBalance, amount)
	if err != nil {
		return err
	}
	// 3. Deduct from Sender (Notice the $1, $2 fix here!)
	_, err = tx.Exec(ctx, "UPDATE wallets SET balance = balance - $1 WHERE id=$2", amount, fromWalletID)
	if err != nil {
		return err
	}
	// 4. Add to Receiver
	_, err = tx.Exec(ctx, "UPDATE wallets SET balance = balance + $1 WHERE id=$2", amount, toWalletID)
	if err != nil {
		return err
	}
	// 5. Insert the audit logs into the transactions ledger
	_, err = tx.Exec(ctx, `
		INSERT INTO transactions (id, wallet_id, amount, balance_before, balance_now, type, reference, status, created_at)
		VALUES ($1, $2, $3, $4, $5, 'DEBIT', $6, 'SUCCESS', NOW()),
		       ($7, $8, $9, $10, $11, 'CREDIT', $6, 'SUCCESS', NOW())
	`, uuid.New(), fromWalletID, amount, fromBalance, frmRes, reference,
		uuid.New(), toWalletID, amount, toBalance, subRes)
	if err != nil {
		return err
	}

	// 6. Save events data to the outbox_events
	eventData := map[string]any{
		"sender_wallet":   fromWalletID,
		"receiver_wallet": toWalletID,
		"amount":          amount,
		"reference":       reference,
		"time_stamp":      time.Now(),
	}
	jsonData, err := json.Marshal(eventData)
	if err != nil {
		return err
	}

	outboxQuery := "INSERT INTO outbox_events(aggregate_type,aggregate_id, event_type, payload,status) VALUES($1, $2, $3, $4, $5)"
	_, err = tx.Exec(ctx, outboxQuery, "WALLET", reference, "transfer.completed", jsonData, "PENDING")
	if err != nil {
		return fmt.Errorf("failed to insert into outbox_event %v", err)
	}

	// 7. Track funds transfer from INITIATED - PROCESSING
	transferQuery := `INSERT INTO transfers (id, reference, from_wallet_id, to_wallet_id, recipient_name, recipient_email, amount, currency, status, initiated_at, processing_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'NGN', 'PROCESSING', NOW(), NOW())`
	_, err = tx.Exec(ctx, transferQuery, uuid.New(), reference, fromWalletID, toWalletID, recipientName, recipientEmail, amount)
	if err != nil {
		return fmt.Errorf("error tracking transfers %v", err)
	}

	// 8. If everything succeeded, commit!
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}
func (s *PostgresStore) GetPendingOutboxEvent(ctx context.Context, limit int) ([]model.OutboxEvents, error) {
	query := "SELECT id, aggregate_type, aggregate_id, event_type, payload FROM outbox_events WHERE status='PENDING' ORDER BY created_at ASC LIMIT $1 FOR UPDATE SKIP LOCKED"
	rows, err := s.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []model.OutboxEvents
	for rows.Next() {
		var out model.OutboxEvents
		if err := rows.Scan(&out.ID, &out.AggregateType, &out.AggregateID, &out.EventType, &out.Payload); err != nil {
			return nil, err
		}
		result = append(result, out)
	}
	return result, nil
}

func (s *PostgresStore) MarkOutboxEventProcessed(ctx context.Context, ID uuid.UUID, reference string) error {
	outBoxQuery := "UPDATE outbox_events SET status='PROCESSED',  processed_at=NOW() WHERE id=$1"
	_, err := s.db.Exec(ctx, outBoxQuery, ID)
	if err != nil {
		return err
	}
	transferQuery := `UPDATE transfers SET status='DELIVERED', delivered_at=NOW() WHERE reference=$1 `
	_, err = s.db.Exec(ctx, transferQuery, reference)
	if err != nil {
		return err
	}

	return nil
}
func addCheck(a, b int) (int, error) {
	c := a + b
	if c < a || c < b {
		return 0, errors.New("amount over flow")
	}
	return c, nil
}

func subCheck(balance, amount int) (int, error) {
	if amount == 0 {
		return 0, errors.New("error invalid amount, amount cannot be 0")
	}
	if amount > balance {
		return 0, errors.New("error insufficient balance")
	}
	return balance - amount, nil
}

func (s *PostgresStore) EnsureSchema(ctx context.Context) error {
	schemaSql := `
     CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    full_name VARCHAR(120) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS wallets (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    balance BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0),
    currency VARCHAR(10) NOT NULL DEFAULT 'NGN',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY,
    wallet_id UUID NOT NULL REFERENCES wallets(id),
    amount BIGINT NOT NULL,
    balance_before BIGINT NOT NULL,
    balance_now BIGINT NOT NULL,
    type VARCHAR(10) NOT NULL,
    reference VARCHAR(120) NOT NULL,
    status VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS transfers (
    id UUID PRIMARY KEY,
    reference VARCHAR(120) UNIQUE NOT NULL,
    from_wallet_id UUID NOT NULL,
    to_wallet_id UUID NOT NULL,
    recipient_name VARCHAR(120) NOT NULL,
    recipient_email VARCHAR(255) NOT NULL,
    amount BIGINT NOT NULL,
    currency VARCHAR(10) NOT NULL DEFAULT 'NGN',
    status VARCHAR(20) NOT NULL DEFAULT 'INITIATED',
    initiated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processing_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS outbox_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_type VARCHAR(50) NOT NULL,
    aggregate_id VARCHAR(100) NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_outbox_pending ON outbox_events (status, created_at);
`
	_, err := s.db.Exec(ctx, schemaSql)
	if err != nil {
		return err
	}
	return nil
}

func (s *PostgresStore) FundWallet(ctx context.Context, walletID uuid.UUID, amount int, reference string) (int, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	selectQuery := `SELECT balance FROM wallets WHERE id=$1 FOR UPDATE`
	var balance int
	if err := tx.QueryRow(ctx, selectQuery, walletID).Scan(&balance); err != nil {
		return 0, err
	}
	newBalance, err := addCheck(balance, amount)
	if err != nil {
		return 0, err
	}

	updateQuery := `UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2`
	if _, err := tx.Exec(ctx, updateQuery, newBalance, walletID); err != nil {
		return 0, err
	}
	insertQuery := `INSERT INTO transactions (id, wallet_id, amount, balance_before, balance_now, type, reference, status, created_at) VALUES ($1, $2, $3, $4, $5, 'CREDIT', $6, 'SUCCESS', NOW())`
	if _, err := tx.Exec(ctx, insertQuery, uuid.New(), walletID, amount, balance, newBalance, reference); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return newBalance, nil
}

/*
ListUserTransactions(ctx context.Context, walletID uuid.UUID, limit int) ([]model.Transaction, error)
SELECT id, wallet_id, amount, balance_before, balance_now, type, reference, status, created_at FROM
transactions WHERE wallet_id=$1 ORDER BY created_at DESC LIMIT $2 (initialize result :=
[]model.Transaction{} so it returns [] instead of null in JSON when empty!).
ListUserTransfers(ctx context.Context, walletID uuid.UUID, limit int) ([]model.Transfer, error)
SELECT id, reference, from_wallet_id, to_wallet_id, recipient_name, recipient_email, amount,currency
, status, initiated_at, processing_at, delivered_at FROM transfers WHERE from_wallet_id=$1 OR to_wallet_id=$1
ORDER BY initiated_at DESC LIMIT $2.
GetTransferByReference(ctx context.Context, reference string) (*model.Transfer, error) Same SELECT ..
. FROM transfers WHERE reference=$1.
*/

func (s *PostgresStore) ListUserTransactions(ctx context.Context, walletID uuid.UUID, limit int) ([]model.Transaction, error) {
	query := `SELECT id, wallet_id, amount, balance_before, balance_now, type, reference, status, created_at FROM
transactions WHERE wallet_id=$1 ORDER BY created_at DESC LIMIT $2`
	var result = []model.Transaction{}
	rows, err := s.db.Query(ctx, query, walletID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var res model.Transaction
		if err := rows.Scan(&res.ID, &res.WalletID, &res.Amount, &res.BalanceBefore, &res.BalanceNow, &res.Type, &res.Reference, &res.Status, &res.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, res)
	}
	return result, nil
}

func (s *PostgresStore) ListUserTransfers(ctx context.Context, walletID uuid.UUID, limit int) ([]model.Transfer, error) {
	query := `SELECT id, reference, from_wallet_id, to_wallet_id, recipient_name, recipient_email, amount,currency
, status, initiated_at, processing_at, delivered_at FROM transfers WHERE from_wallet_id=$1 OR to_wallet_id=$1
ORDER BY initiated_at DESC LIMIT $2`
	rows, err := s.db.Query(ctx, query, walletID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result = []model.Transfer{}
	for rows.Next() {
		var res model.Transfer
		if err := rows.Scan(
			&res.ID,
			&res.Reference,
			&res.FromWalletID,
			&res.ToWalletID,
			&res.RecipientName,
			&res.RecipientEmail,
			&res.Amount,
			&res.Currency,
			&res.Status,
			&res.InitiatedAt,
			&res.ProcessingAt,
			&res.DeliveredAt,
		); err != nil {
			return nil, err
		}
		result = append(result, res)
	}
	return result, nil
}

func (s *PostgresStore) GetTransferByReference(ctx context.Context, reference string) (*model.Transfer, error) {
	query := `SELECT id, reference, from_wallet_id, to_wallet_id, recipient_name, recipient_email, amount,currency
, status, initiated_at, processing_at, delivered_at FROM transfers WHERE reference=$1`
	var trans model.Transfer
	if err := s.db.QueryRow(ctx, query, reference).Scan(
		&trans.ID,
		&trans.Reference,
		&trans.FromWalletID,
		&trans.ToWalletID,
		&trans.RecipientName,
		&trans.RecipientEmail,
		&trans.Amount,
		&trans.Currency,
		&trans.Status,
		&trans.InitiatedAt,
		&trans.ProcessingAt,
		&trans.DeliveredAt,
	); err != nil {
		return nil, err
	}
	return &trans, nil
}
