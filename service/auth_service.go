package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"strings"
	"time"
	"wallet-api/model"
	"wallet-api/storage"
)

type AuthRepo interface {
	RegisterUserWithWallet(ctx context.Context, user model.User, wallet model.Wallet) error
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	UpdateUserPassword(ctx context.Context, userID uuid.UUID, newHash string) error
	GetWalletByUserID(ctx context.Context, userID uuid.UUID) (*model.Wallet, error)
}
type AuthResponse struct {
	Token  string       `json:"token"`
	User   model.User   `json:"user"`
	Wallet model.Wallet `json:"wallet"`
}

type ProfileResponse struct {
	User   *model.User   `json:"user"`
	Wallet *model.Wallet `json:"wallet"`
}

type AuthService struct {
	repo     AuthRepo
	cache    storage.CacheStorage
	jwtToken string
}

func NewAuthService(rep AuthRepo, cache storage.CacheStorage, jToken string) *AuthService {
	return &AuthService{
		repo:     rep,
		cache:    cache,
		jwtToken: jToken,
	}
}

func (a *AuthService) Register(ctx context.Context, fullName, email, password string) (*AuthResponse, error) {
	if fullName == "" || email == "" || password == "" {
		return nil, errors.New("error invalid user detail")
	}
	// Ensure email does not contain space before and after it
	e := strings.TrimSpace(email)
	// Email should be stored in the db in lower case
	sanitizedEmail := strings.ToLower(e)

	// Ensure password length should be greater than or equal to 6
	if len(password) < 6 {
		return nil, errors.New("invalid password, password length must be or greater")
	}

	// Generate hash password
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("error encrypting password %v", err)
	}
	// Prepare user data for user creation
	user := model.User{
		ID:           uuid.New(),
		FullName:     fullName,
		Email:        sanitizedEmail,
		PasswordHash: string(hashedPwd),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Prepare user wallet for wallet creation
	wallet := model.Wallet{
		ID:        uuid.New(),
		UserID:    user.ID,
		Balance:   5000000,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Currency:  "NGN",
	}
	if err := a.repo.RegisterUserWithWallet(ctx, user, wallet); err != nil {
		return nil, fmt.Errorf("error onboarding user %v", err)
	}
	token, err := a.GenerateToken(user.ID.String())
	if err != nil {
		return nil, err
	}
	return &AuthResponse{
		Token:  token,
		User:   user,
		Wallet: wallet,
	}, nil
}

func (a *AuthService) Login(ctx context.Context, email, password string) (*AuthResponse, error) {
	// Trim the email and lowercase the email
	e := strings.TrimSpace(email)
	sanitizedEmail := strings.ToLower(e)
	user, err := a.repo.GetUserByEmail(ctx, sanitizedEmail)
	if err != nil {
		return nil, fmt.Errorf("invalid email or user does not ecist %v", err)
	}
	// Validate password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("invalid email or password %v", err)
	}
	// Fetch user detail using userID
	wal, err := a.repo.GetWalletByUserID(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("error wallet does not exist %v", err)
	}

	// Generate Token
	token, err := a.GenerateToken(user.ID.String())
	if err != nil {
		return nil, err
	}
	return &AuthResponse{
		Token:  token,
		User:   *user,
		Wallet: *wal,
	}, nil
}

/*
ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error:
Validate len(newPassword) >= 6, parse uid, err := uuid.Parse(userID).
Fetch user (GetUserByID), verify oldPassword with bcrypt.CompareHashAndPassword.
Hash newPassword with bcrypt.GenerateFromPassword, call s.repo.UpdateUserPassword(ctx, uid, string(newHash)).
*/

func (a *AuthService) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	// Ensure the new password length is greater than or equal to 6
	if len(newPassword) < 6 {
		return errors.New("password length is too small")
	}

	// Parse userID to be uuid
	id, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("error invalid user id %v", err)
	}

	// Fetch user detail
	us, err := a.repo.GetUserByID(ctx, id)
	if err != nil {
		return fmt.Errorf("error fetching user %v", err)
	}

	// Ensure that existing and old password are the same
	if err := bcrypt.CompareHashAndPassword([]byte(us.PasswordHash), []byte(oldPassword)); err != nil {
		return fmt.Errorf("error invalid passwoerd %v", err)
	}

	// Hash new password
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("error encrypting password %v", err)
	}

	// Update user password
	if err := a.repo.UpdateUserPassword(ctx, id, string(hashedPwd)); err != nil {
		return fmt.Errorf("error changing user password %v", err)
	}
	return nil
}

func (a *AuthService) Logout(ctx context.Context, jti string, exp int64) error {
	ttl := time.Until(time.Unix(exp, 0))
	if ttl > 0 {
		if err := a.cache.Set(ctx, "blacklist:jwt:"+jti, "1", ttl); err != nil {
			return err
		}
	}
	return nil
}

/*
GetProfile(ctx context.Context, userID string) (*model.User, *model.Wallet, error):
Parse UUID, fetch user (GetUserByID) + wallet (GetWalletByUserID), return both!
*/

func (a *AuthService) GetProfile(ctx context.Context, userID string) (*ProfileResponse, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user_id %v", err)
	}
	us, err := a.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error fetching user detail %v", err)
	}
	wal, err := a.repo.GetWalletByUserID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error fetching user wallet %v", err)
	}
	return &ProfileResponse{
		User:   us,
		Wallet: wal,
	}, nil
}

/*
jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{ "sub": userID, "jti": uuid.NewString(), "iat": time.Now().Unix(), "exp": time.Now().Add(24 * time.Hour).Unix() }).
Sign and return token.SignedString([]byte(s.jwtSecret)).

*/
func (a *AuthService) GenerateToken(userID string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": userID, "jti": uuid.NewString(), "iat": time.Now().Unix(), "exp": time.Now().Add(24 * time.Hour).Unix()})
	return token.SignedString([]byte(a.jwtToken))
}
