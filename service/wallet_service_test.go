package service

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
	"wallet-api/model"
	"wallet-api/storage"
)

var (
	senderID   = uuid.New()
	receiverID = uuid.New()
	walletID   = uuid.New()
	email      = "musa@test.com"
)

type WalletRepo struct {
	walletsByUser map[uuid.UUID]*model.Wallet
	walletByID    map[uuid.UUID]*model.Wallet
	usersByEmail  map[string]*model.User
	txExists      map[string]bool
	transfers     map[string]*model.Transfer
}

func NewWalletRepo() WalletRepo {
	return WalletRepo{
		walletsByUser: make(map[uuid.UUID]*model.Wallet),
		walletByID:    make(map[uuid.UUID]*model.Wallet),
		usersByEmail:  make(map[string]*model.User),
		txExists:      make(map[string]bool),
		transfers:     make(map[string]*model.Transfer),
	}
}

func (w WalletRepo) TransactionExists(ctx context.Context, reference string) (bool, error) {
	return w.txExists[reference], nil

}

func (w WalletRepo) GetWalletByID(ctx context.Context, walletID uuid.UUID) (*model.Wallet, error) {
	wal, exist := w.walletByID[walletID]
	if !exist {
		return nil, errors.New("wallet does not exist")
	}
	return wal, nil
}

func (w WalletRepo) CreateWallet(ctx context.Context, data model.Wallet) error {
	w.walletByID[senderID] = &model.Wallet{
		ID:        data.ID,
		UserID:    data.UserID,
		Balance:   data.Balance,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Currency:  data.Currency,
	}
	return nil
}

func (w WalletRepo) ExecuteTransfer(ctx context.Context, fromWalletID, toWalletID uuid.UUID, amount int, recipientName, recipientEmail string, reference string) error {
	recipientEmail = email
	trx := &model.Transfer{
		ID:             uuid.New(),
		Reference:      reference,
		FromWalletID:   fromWalletID,
		ToWalletID:     toWalletID,
		RecipientName:  recipientName,
		RecipientEmail: recipientEmail,
		Amount:         amount,
		Currency:       "NGN",
		Status:         "PROCESSING",
		InitiatedAt:    time.Now(),
	}
	w.transfers[reference] = trx
	return nil
}

func (w WalletRepo) GetPendingOutboxEvent(ctx context.Context, limit int) ([]model.OutboxEvents, error) {
	//TODO implement me
	panic("implement me")
}

func (w WalletRepo) MarkOutboxEventProcessed(ctx context.Context, ID uuid.UUID, reference string) error {
	//TODO implement me
	panic("implement me")
}

func (w WalletRepo) GetWalletByUserID(ctx context.Context, userID uuid.UUID) (*model.Wallet, error) {
	wal, exist := w.walletsByUser[userID]
	if !exist {
		return nil, errors.New("user's wallet detail does not exist")
	}
	return wal, nil
}

func (w WalletRepo) GetWalletAndOwnerByEmail(ctx context.Context, e string) (*model.Wallet, *model.User, error) {
	// Get user by email
	us, exist := w.usersByEmail[e]
	if !exist {
		return nil, nil, errors.New("error user does not exist")
	}
	wal, exist := w.walletsByUser[us.ID]
	if !exist {
		return nil, nil, errors.New("error user's wallet does not exist")
	}
	return wal, us, nil
}

func (w WalletRepo) FundWallet(ctx context.Context, walletID uuid.UUID, amount int, reference string) (int, error) {
	wal := &model.Wallet{
		ID:        walletID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Currency:  "NGN",
	}
	reference = "FUND-" + uuid.NewString()[:8]
	w.walletByID[walletID] = wal
	return amount, nil
}

func (w WalletRepo) ListUserTransactions(ctx context.Context, walletID uuid.UUID, limit int) ([]model.Transaction, error) {
	//TODO implement me
	panic("implement me")
}

func (w WalletRepo) ListUserTransfers(ctx context.Context, walletID uuid.UUID, limit int) ([]model.Transfer, error) {
	//TODO implement me
	panic("implement me")
}

func (w WalletRepo) GetTransferByReference(ctx context.Context, reference string) (*model.Transfer, error) {
	trf, exist := w.transfers[reference]
	if !exist {
		return nil, errors.New("error transfer does not exist")
	}
	return trf, nil
}

type MockCache struct {
	store      storage.CacheStorage
	deletedKey []string
	inMemo     map[string]string
}

func (m *MockCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if b, ok := value.([]byte); ok {
		m.inMemo[key] = string(b)
	}
	return nil
}

func (m *MockCache) Get(ctx context.Context, key string) (string, error) {
	v, exist := m.inMemo[key]
	if !exist {
		return "", errors.New("error fetching cache data")
	}
	return v, nil
}

func (m *MockCache) Del(ctx context.Context, key string) error {
	m.deletedKey = append(m.deletedKey, key)
	return nil
}

func (m *MockCache) Incr(ctx context.Context, key string) (int64, error) {
	//TODO implement me
	panic("implement me")
}

func (m *MockCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	//TODO implement me
	panic("implement me")
}

func (m *MockCache) SetNX(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	//TODO implement me
	panic("implement me")
}

func NewMockCache() *MockCache {
	return &MockCache{
		deletedKey: make([]string, 0, 0),
		inMemo:     make(map[string]string),
	}
}

func TestWalletService_TransferFunds(t *testing.T) {
	tests := []struct {
		name           string
		recipientEmail string
		amount         int
		reference      string
		expectErr      bool
		errContains    string
	}{
		{name: "valid transfer succeeds", recipientEmail: "sodiq@test.com", amount: 5000, reference: "TX-OK", expectErr: false},
		{name: "zero amount rejected", recipientEmail: "sodiq@test.com", amount: 0, reference: "TX-ZERO", expectErr: true, errContains: "greater than zero"},
		{name: "self transfer blocked", recipientEmail: "musa@test.com", amount: 1000, reference: "TX-SELF", expectErr: true, errContains: "self transfer"},
		{name: "duplicate reference blocked", recipientEmail: "sodiq@test.com", amount: 1000, reference: "TX-DUP", expectErr: true, errContains: "duplicate"},
		{name: "insufficient funds rejected", recipientEmail: "sodiq@test.com", amount: 999999, reference: "TX-LOW", expectErr: true, errContains: "insufficient"},
	}

	for _, ts := range tests {
		t.Run(ts.name, func(t *testing.T) {
			// Initialize the mock data storage repo
			repo := NewWalletRepo()
			// Initialize mock storage repo
			cache := NewMockCache()
			// Initialize the wallet service
			srv := NewWalletService(repo, cache)
			// Since the mock(in-memory and cache) are empty we need to initialize them
			repo.usersByEmail["sodiq@test.com"] = &model.User{
				ID:       receiverID,
				FullName: "Sodiq",
				Email:    "sodiq@test.com",
			}
			repo.usersByEmail["musa@test.com"] = &model.User{
				ID:       senderID,
				FullName: "Musa",
				Email:    "musa@test.com",
			}

			repo.walletsByUser[senderID] = &model.Wallet{
				ID:       uuid.New(),
				UserID:   senderID,
				Balance:  5000,
				Currency: "NGN",
			}

			repo.walletsByUser[receiverID] = &model.Wallet{
				ID:       uuid.New(),
				UserID:   receiverID,
				Balance:  10000,
				Currency: "NGN",
			}
			repo.txExists["TX-DUP"] = true

			transf, err := srv.TransferFunds(context.Background(), senderID.String(), ts.recipientEmail, ts.amount, ts.reference)
			if ts.expectErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), ts.errContains)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, transf)
				assert.Equal(t, "PROCESSING", transf.Status)
				assert.Equal(t, len(cache.deletedKey), 2)

			}
		})
	}
}

func TestWalletService_GetWalletBalance(t *testing.T) {
	tests := []struct {
		name        string
		walletID    uuid.UUID
		expectedErr bool
	}{
		{
			name:        "valid wallet id",
			walletID:    walletID,
			expectedErr: false,
		},
		{
			name:        "invalid wallet id",
			walletID:    uuid.New(),
			expectedErr: true,
		},
	}

	for _, ts := range tests {
		t.Run(ts.name, func(t *testing.T) {
			// Initialize the mock data storage repo
			repo := NewWalletRepo()
			// Initialize mock storage repo
			cache := NewMockCache()
			// Initialize the wallet service
			srv := NewWalletService(repo, cache)

			// Persist data for walletID in model.Wallet == It is currently empty
			repo.walletByID[walletID] = &model.Wallet{
				ID:        walletID,
				UserID:    senderID,
				Balance:   50000,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				Currency:  "NGN",
			}

			// The user in-memo storage is currently empty so initialize using email
			repo.usersByEmail["musa@test.com"] = &model.User{
				ID:       senderID,
				FullName: "Musa",
				Email:    "musa@test.com",
			}

			// The wallet in-memo storage(for wallet by senderID) is currently empty so initialize it too
			repo.walletsByUser[senderID] = &model.Wallet{
				ID:        walletID,
				UserID:    senderID,
				Balance:   50000,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				Currency:  "NGN",
			}
			balance, err := srv.GetWalletBalance(context.Background(), ts.walletID.String())
			if ts.expectedErr {
				assert.Error(t, err)
				assert.Nil(t, balance)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, balance)
				assert.Equal(t, 50000, balance.Balance)
			}
		})
	}
}

func TestWalletService_CreateWallet(t *testing.T) {
	tests := []struct {
		name        string
		amount      int
		expectedErr bool
	}{
		{
			name:        "invalid amount",
			amount:      0,
			expectedErr: true,
		},
		{
			name:        "valid amount",
			amount:      500000,
			expectedErr: false,
		},
	}
	for _, ts := range tests {
		t.Run(ts.name, func(t *testing.T) {
			repo := NewWalletRepo()
			cache := NewMockCache()
			srv := NewWalletService(repo, cache)
			err := srv.CreateWallet(context.Background(), "NGN", senderID.String(), ts.amount)
			if ts.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
func TestWalletService_FundWallet(t *testing.T) {
	tests := []struct {
		name        string
		userID      uuid.UUID
		amount      int
		expectedErr bool
	}{
		{
			name:        "valid amount",
			userID:      senderID,
			amount:      500000,
			expectedErr: false,
		},
		{
			name:        "invalid amount",
			userID:      senderID,
			amount:      0,
			expectedErr: true,
		},
		{
			name:        "invalid userID",
			userID:      uuid.New(),
			amount:      500000,
			expectedErr: true,
		},
	}
	for _, ts := range tests {
		t.Run(ts.name, func(t *testing.T) {
			repo := NewWalletRepo()
			cache := NewMockCache()
			srv := NewWalletService(repo, cache)
			_, err := srv.FundWallet(context.Background(), ts.userID.String(), ts.amount)
			if ts.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NotNil(t, err)
			}

		})
	}
}
func TestWalletService_LookUpRecipient(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		expectedErr bool
	}{
		{
			name:        "valid email",
			email:       email,
			expectedErr: false,
		},
		{
			name:        "invalid email",
			email:       "sodiq@test.com",
			expectedErr: true,
		},
	}
	for _, ts := range tests {
		t.Run(ts.name, func(t *testing.T) {
			repo := NewWalletRepo()
			cache := NewMockCache()
			repo.usersByEmail[email] = &model.User{
				ID:       senderID,
				FullName: "Musa",
				Email:    email,
			}
			repo.walletsByUser[senderID] = &model.Wallet{
				ID:        walletID,
				UserID:    senderID,
				Balance:   500000,
				CreatedAt: time.Time{},
				UpdatedAt: time.Time{},
				Currency:  "NGN",
			}
			srv := NewWalletService(repo, cache)
			resp, err := srv.LookUpRecipient(context.Background(), ts.email)
			if ts.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NotNil(t, resp)
				assert.NoError(t, err)
			}
		})
	}
}
