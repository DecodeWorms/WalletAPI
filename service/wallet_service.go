package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"log"
	"strings"
	"time"
	"wallet-api/model"
	"wallet-api/storage"
)

// WalletRepository defines the database actions we need
type WalletRepository interface {
	// Step 2: Check for Idempotency
	TransactionExists(ctx context.Context, reference string) (bool, error)

	// Step 3 & 4: Get a wallet to check existence and balance
	GetWalletByID(ctx context.Context, walletID uuid.UUID) (*model.Wallet, error)

	// Create user wallet
	CreateWallet(ctx context.Context, data model.Wallet) error

	// Step 5: Execute the actual atomic database transaction
	ExecuteTransfer(ctx context.Context, fromWalletID, toWalletID uuid.UUID, amount int, recipientName, recipientEmail string, reference string) error
	GetPendingOutboxEvent(ctx context.Context, limit int) ([]model.OutboxEvents, error)
	MarkOutboxEventProcessed(ctx context.Context, ID uuid.UUID, reference string) error

	GetWalletByUserID(ctx context.Context, userID uuid.UUID) (*model.Wallet, error)
	GetWalletAndOwnerByEmail(ctx context.Context, email string) (*model.Wallet, *model.User, error)
	FundWallet(ctx context.Context, walletID uuid.UUID, amount int, reference string) (int, error)
	ListUserTransactions(ctx context.Context, walletID uuid.UUID, limit int) ([]model.Transaction, error)
	ListUserTransfers(ctx context.Context, walletID uuid.UUID, limit int) ([]model.Transfer, error)
	GetTransferByReference(ctx context.Context, reference string) (*model.Transfer, error)
}

type Wallet struct {
	UserID   string `json:"user_id"`
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
}
type UserBalance struct {
	WalletID uuid.UUID
	Balance  int
}

type LookUpResponse struct {
	User   *model.User   `json:"user"`
	Wallet *model.Wallet `json:"wallet"`
}

type WalletService struct {
	repo  WalletRepository
	cache storage.CacheStorage
}

func NewWalletService(repo WalletRepository, cache storage.CacheStorage) *WalletService {
	return &WalletService{repo: repo, cache: cache}
}

func (s *WalletService) GetWalletBalance(ctx context.Context, walletID string) (*UserBalance, error) {
	// Parse walletID
	walID, err := uuid.Parse(walletID)
	if err != nil {
		return nil, err
	}

	// Fetch user wallet balance from the cache to prevent the primary db from overwhelming with concurrent requests
	userWallets, err := s.cache.Get(ctx, "user:"+walletID)
	if err == nil {
		// Cache hit then return the result immediately
		var cacheWalletResult UserBalance
		if err := json.Unmarshal([]byte(userWallets), &cacheWalletResult); err != nil {

		}
		return &cacheWalletResult, nil
	}
	// if cache miss!
	dbWalletResult, err := s.repo.GetWalletByID(ctx, walID)
	if err != nil {
		return nil, err
	}
	// Update cache and return the result to the client == cache-aside
	d := UserBalance{
		WalletID: dbWalletResult.ID,
		Balance:  dbWalletResult.Balance,
	}
	data, err := json.Marshal(d)
	if err == nil {
		if cacheErr := s.cache.Set(ctx, "user:"+walletID, data, 30*time.Second); err != nil {
			log.Printf("Redis failed to cache data %v", cacheErr)
		}
	}
	return &d, nil
}

func (s *WalletService) CreateWallet(ctx context.Context, currency, userID string, amount int) error {
	// Validate amount is not a negative value
	if amount <= 0 {
		return errors.New("invalid amount, amount must be more than 0")
	}
	walletID := uuid.New()
	parseUserID, err := uuid.Parse(userID)
	if err != nil {
		return errors.New("error parsing userID")
	}
	storageData := model.Wallet{
		ID:        walletID,
		UserID:    parseUserID,
		Balance:   amount,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Currency:  currency,
	}
	if err := s.repo.CreateWallet(ctx, storageData); err != nil {
		return fmt.Errorf("error creating user wallet %v", err)
	}
	return nil
}

// TransferFunds moves money from one wallet to another
func (s *WalletService) TransferFunds(ctx context.Context, senderUserID, recipientEmail string, amount int, reference string) (*model.Transfer, error) {
	// 1. Ensure the amount is valid
	if amount <= 0 {
		return nil, errors.New("transfer amount must be greater than zero")
	}

	// Sanitized the recipientEmail
	sanitizedEmail := strings.ToLower(strings.TrimSpace(recipientEmail))

	// Parse senderUserID
	usID, err := uuid.Parse(senderUserID)
	if err != nil {
		return nil, fmt.Errorf("error parsing sendder user ID %v", err)
	}

	// Fetch sender wallet
	senderWallet, err := s.repo.GetWalletByUserID(ctx, usID)
	if err != nil {
		return nil, fmt.Errorf("error getting sender wallet %v", err)
	}

	// Fetch receiver wallet
	recWallet, recUser, err := s.repo.GetWalletAndOwnerByEmail(ctx, sanitizedEmail)
	if err != nil {
		return nil, fmt.Errorf("error fetching receiver wallet and detail %v", err)
	}

	// Guard against self transfer
	if recWallet.ID == senderWallet.ID {
		return nil, fmt.Errorf("error: self transfer not allowed")
	}

	// 2. Check for Idempotency (Has this happened before?)
	exists, err := s.repo.TransactionExists(ctx, reference)
	if err != nil {
		return nil, err // Real DB crash
	}
	if exists {
		return nil, errors.New("duplicate transaction reference") // Idempotency caught it!
	}

	// 3. Validate sender wallet and check balance
	if senderWallet.Balance < amount {
		return nil, errors.New("insufficient funds")
	}

	// 4. Execute the ACID Database Transaction
	err = s.repo.ExecuteTransfer(ctx, senderWallet.ID, recWallet.ID, amount, recUser.FullName, sanitizedEmail, reference)
	if err != nil {
		return nil, errors.New("transfer failed during execution: " + err.Error())
	}

	/* If step 4 is successful then we invalidate the cache so that we do not
	have stale balances for both sender and receiver
	*/
	_ = s.cache.Del(ctx, "user:"+senderWallet.ID.String())
	_ = s.cache.Del(ctx, "user:"+recWallet.ID.String())
	transfer, err := s.repo.GetTransferByReference(ctx, reference)
	if err != nil {
		return nil, fmt.Errorf("error generating transfer detail %v", err)
	}
	return transfer, nil
}

func (s *WalletService) FundWallet(ctx context.Context, userID string, amount int) (int, error) {
	// Validate transfer amount
	if amount <= 0 {
		return 0, errors.New("amount MUST be greater than 0")
	}

	// Parsing userID
	usId, err := uuid.Parse(userID)
	if err != nil {
		return 0, fmt.Errorf("error parsing user ID %v", err)
	}

	// Fetch user wallet
	userWal, err := s.repo.GetWalletByUserID(ctx, usId)
	if err != nil {
		return 0, fmt.Errorf("error fetching user wallet %v", err)
	}

	// Fund the user wallet
	fnd, err := s.repo.FundWallet(ctx, userWal.ID, amount, "FUND-"+uuid.NewString()[:8])
	if err != nil {
		return 0, fmt.Errorf("error funding user wallet %v", err)
	}
	_ = s.cache.Del(ctx, "user:"+userWal.ID.String())
	return fnd, nil
}

func (s *WalletService) LookUpRecipient(ctx context.Context, email string) (*LookUpResponse, error) {
	sanitizedEmail := strings.ToLower(strings.TrimSpace(email))
	wallet, user, err := s.repo.GetWalletAndOwnerByEmail(ctx, sanitizedEmail)
	if err != nil {
		return nil, fmt.Errorf("error fetching recipient detail %v", err)
	}
	return &LookUpResponse{
		User:   user,
		Wallet: wallet,
	}, nil
}

func (s *WalletService) GetMyTransactions(ctx context.Context, userIDStr string) ([]model.Transaction, error) {
	/*
		fetches user's wallet and calls s.repo.ListUserTransactions(ctx, wallet.ID, 50).
	*/
	// Parse userID
	usID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("error parsing userID %v", err)
	}
	// Fetch user wallet detail
	usWal, err := s.repo.GetWalletByUserID(ctx, usID)
	if err != nil {
		return nil, fmt.Errorf("error fetching %v", err)
	}

	// Fetch user transactions
	trx, err := s.repo.ListUserTransactions(ctx, usWal.ID, 50)
	if err != nil {
		return nil, fmt.Errorf("error fetching user list of transactions %v", err)
	}
	return trx, nil
}

func (s *WalletService) GetMyTransfers(ctx context.Context, userIDStr string) ([]model.Transfer, error) {
	//fetches user's wallet and calls s.repo.ListUserTransfers(ctx, wallet.ID, 50).

	// Parse userID
	usID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("error parsing userID %v", err)
	}
	// Fetch user wallet detail
	usWal, err := s.repo.GetWalletByUserID(ctx, usID)
	if err != nil {
		return nil, fmt.Errorf("error fetching %v", err)
	}
	// Fetch user list of transfer
	tf, err := s.repo.ListUserTransfers(ctx, usWal.ID, 50)
	if err != nil {
		return nil, fmt.Errorf("error listing user transfers %v", err)
	}
	return tf, nil
}

func (s *WalletService) GetTransferStatus(ctx context.Context, reference string) (*model.Transfer, error) {
	return s.repo.GetTransferByReference(ctx, reference)
}
