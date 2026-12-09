package storage

import (
	"context"
	"github.com/google/uuid"
	"wallet-api/model"
)

func (s *PostgresStore) RegisterUserWithWallet(ctx context.Context, user model.User, wallet model.Wallet) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	userQuery := `INSERT INTO users(id, full_name, email , password_hash, created_at, updated_at)VALUES($1,$2,$3,$4,$5,$6)`
	_, err = tx.Exec(ctx, userQuery, user.ID, user.FullName, user.Email, user.PasswordHash, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return err
	}
	walletQuery := `INSERT INTO wallets(id, user_id, balance , currency, created_at, updated_at)VALUES($1,$2,$3,$4,$5,$6)`
	_, err = tx.Exec(ctx, walletQuery, wallet.ID, wallet.UserID, wallet.Balance, wallet.Currency, wallet.CreatedAt, wallet.UpdatedAt)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}
func (s *PostgresStore) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `SELECT id, full_name, email, password_hash, created_at, updated_at FROM users WHERE email=$1`
	var result model.User
	err := s.db.QueryRow(ctx, query, email).Scan(
		&result.ID,
		&result.FullName,
		&result.Email,
		&result.PasswordHash,
		&result.CreatedAt,
		&result.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *PostgresStore) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {

	query := `SELECT id, full_name, email, password_hash, created_at, updated_at FROM users WHERE id=$1`
	var result model.User
	err := s.db.QueryRow(ctx, query, id).Scan(
		&result.ID,
		&result.FullName,
		&result.Email,
		&result.PasswordHash,
		&result.CreatedAt,
		&result.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *PostgresStore) UpdateUserPassword(ctx context.Context, userID uuid.UUID, newHash string) error {
	query := `UPDATE users SET password_hash=$1, updated_at=NOW() WHERE id=$2`
	_, err := s.db.Exec(ctx, query, newHash, userID)
	if err != nil {
		return err
	}
	return nil
}

func (s *PostgresStore) GetWalletByUserID(ctx context.Context, userID uuid.UUID) (*model.Wallet, error) {
	query := `SELECT id, user_id, balance, currency, created_at, updated_at FROM wallets WHERE user_id=$1`
	var result model.Wallet
	if err := s.db.QueryRow(ctx, query, userID).Scan(
		&result.ID,
		&result.UserID,
		&result.Balance,
		&result.Currency,
		&result.CreatedAt,
		&result.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *PostgresStore) GetWalletAndOwnerByEmail(ctx context.Context, email string) (*model.Wallet, *model.User, error) {
	userQuery := `SELECT id, full_name, email, password_hash, created_at, updated_at FROM users WHERE email=$1`
	var userResult model.User
	err := s.db.QueryRow(ctx, userQuery, email).Scan(
		&userResult.ID,
		&userResult.FullName,
		&userResult.Email,
		&userResult.PasswordHash,
		&userResult.CreatedAt,
		&userResult.UpdatedAt,
	)
	if err != nil {
		return nil, nil, err
	}
	walletQuery := "SELECT id, user_id, balance ,  currency , created_at ,updated_at FROM wallets WHERE user_id=$1"
	var walletResult model.Wallet
	r := s.db.QueryRow(ctx, walletQuery, userResult.ID)
	err = r.Scan(&walletResult.ID, &walletResult.UserID, &walletResult.Balance, &walletResult.Currency, &walletResult.CreatedAt, &walletResult.UpdatedAt)
	if err != nil {
		return nil, nil, err
	}
	return &walletResult, &userResult, nil
}
