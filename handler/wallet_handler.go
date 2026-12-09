package handler

import (
	"encoding/json"
	"github.com/google/uuid"
	"net/http"
	"wallet-api/middleware"
	"wallet-api/service"
)

// TransferRequest is what the mobile app sends us
type TransferRequest struct {
	RecipientEmail string `json:"recipient_email"`
	Amount         int    `json:"amount"`
	Reference      string `json:"reference"`
}

type FundWalletRequest struct {
	Amount int `json:"amount"`
}

// Wallet is the data sends for creating a new wallet
type Wallet struct {
	UserID   string `json:"user_id"`
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
}

type WalletHandler struct {
	service *service.WalletService
}

func NewWalletHandler(service *service.WalletService) *WalletHandler {
	return &WalletHandler{service: service}
}

// UserWallet fetches user wallet
func (h *WalletHandler) UserWallet(w http.ResponseWriter, r *http.Request) {
	walletID := r.URL.Query().Get("wallet_id")
	if walletID == "" {
		writeError(w, http.StatusBadRequest, "error url parameter is missing")
		return
	}
	// 3. Call our Brain (The Service Layer)
	res, err := h.service.GetWalletBalance(r.Context(), walletID)
	if err != nil {
		// Failed to create a user wallet
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// 4. Success!
	writeJson(w, http.StatusOK, res)
}

// Wallet creates a new user wallet
func (h *WalletHandler) Wallet(w http.ResponseWriter, r *http.Request) {
	// 1. Decode the JSON from the Mobile App
	var req Wallet
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// 3. Call our Brain (The Service Layer)
	err := h.service.CreateWallet(r.Context(), req.Currency, req.UserID, req.Amount)
	if err != nil {
		// Failed to create a user wallet
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// 4. Success!
	writeJson(w, http.StatusOK, map[string]any{"msg": "User wallet created successfully"})
}

// HandleTransfer is the API endpoint
func (h *WalletHandler) HandleTransfer(w http.ResponseWriter, r *http.Request) {
	// 1. Decode the JSON from the Mobile App
	var req TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// If req.Reference == "", fallback to r.Header.Get("X-Idempotency-Key") (or "TX-" + uuid.NewString()[:8]).
	var ref string
	if req.Reference == "" {
		ref = r.Header.Get("X-Idempotency-Key")
		if ref == "" {
			ref = "TX-" + uuid.NewString()[:8]
		}
	} else {
		ref = req.Reference
	}

	id, _ := middleware.GetUserIDFromContext(r.Context())

	// 3. Call our Brain (The Service Layer)
	// ctx context.Context, senderUserID, recipientEmail string, amount int, reference string
	resp, err := h.service.TransferFunds(r.Context(), id, req.RecipientEmail, req.Amount, ref)
	if err != nil {
		// If anything failed (Insufficient funds, Idempotency hit, DB crash)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// 4. Success!
	writeJson(w, http.StatusOK, resp)
}

func (h *WalletHandler) FundWallet(w http.ResponseWriter, r *http.Request) {
	usID, _ := middleware.GetUserIDFromContext(r.Context())
	var request FundWalletRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := h.service.FundWallet(r.Context(), usID, request.Amount)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJson(w, http.StatusOK, map[string]any{"Balance": resp, "message": "Wallet funded successfully"})
}

func (h *WalletHandler) LookUpRecipient(w http.ResponseWriter, r *http.Request) {
	emailParameter := r.URL.Query().Get("email")
	resp, err := h.service.LookUpRecipient(r.Context(), emailParameter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJson(w, http.StatusOK, resp)
}

func (h *WalletHandler) TransactionHistory(w http.ResponseWriter, r *http.Request) {
	usID, _ := middleware.GetUserIDFromContext(r.Context())
	transactions, err := h.service.GetMyTransactions(r.Context(), usID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJson(w, http.StatusOK, transactions)
}

func (h *WalletHandler) ListTransfer(w http.ResponseWriter, r *http.Request) {
	usID, _ := middleware.GetUserIDFromContext(r.Context())
	transactions, err := h.service.GetMyTransfers(r.Context(), usID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJson(w, http.StatusOK, transactions)
}

//TrackTransfer (GET /api/v1/transfers/{ref}): Reads ref := r.PathValue("ref"), calls h.service.GetTransferStatus(r.Context(), ref), returns 200 JSON.

func (h *WalletHandler) TrackTransfer(w http.ResponseWriter, r *http.Request) {
	refParameter := r.URL.Query().Get("ref")
	resp, err := h.service.GetTransferStatus(r.Context(), refParameter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJson(w, http.StatusOK, resp)
}
