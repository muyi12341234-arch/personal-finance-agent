package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/aididalam/llmexpensetracker/internal/llm"
	"github.com/aididalam/llmexpensetracker/internal/service"
	"github.com/aididalam/llmexpensetracker/internal/transport/http/middleware"
	"github.com/aididalam/llmexpensetracker/internal/transport/http/response"
)

const shortcutConfirmationThreshold = 500

type ShortcutHandler struct {
	llmProvider llmProvider
	categorySvc *service.CategoryService
	expenseSvc  *service.ExpenseService
	walletSvc   *service.WalletService
}

type llmProvider interface {
	ParseExpense(ctx context.Context, message string, categories []string, defaultCurrency string) (*llm.ParsedExpense, *llm.Usage, error)
}

func NewShortcutHandler(
	llmProvider llmProvider,
	categorySvc *service.CategoryService,
	expenseSvc *service.ExpenseService,
	walletSvc *service.WalletService,
) *ShortcutHandler {
	return &ShortcutHandler{
		llmProvider: llmProvider,
		categorySvc: categorySvc,
		expenseSvc:  expenseSvc,
		walletSvc:   walletSvc,
	}
}

func (h *ShortcutHandler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	if h.llmProvider == nil || h.categorySvc == nil || h.expenseSvc == nil || h.walletSvc == nil {
		response.ResError(w, "shortcut expense service is not configured", http.StatusServiceUnavailable)
		return
	}

	var body struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.ResError(w, "invalid request body")
		return
	}

	text := strings.TrimSpace(body.Text)
	if text == "" {
		response.ResError(w, "text is required")
		return
	}

	userID := middleware.CurrentUserID(r.Context())
	categorySvc := h.categorySvc.ForUser(userID)
	expenseSvc := h.expenseSvc.ForUser(userID)
	walletSvc := h.walletSvc.ForUser(userID)

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	categories, err := categorySvc.Names()
	if err != nil {
		response.ResError(w, "failed to load categories", http.StatusInternalServerError)
		return
	}

	parsed, _, err := h.llmProvider.ParseExpense(ctx, text, categories, "")
	if err != nil {
		response.ResError(w, "LLM parse failed", http.StatusInternalServerError)
		return
	}
	if parsed == nil {
		response.ResError(w, "amount is required")
		return
	}
	parsed.Normalize()

	if !parsed.IsExpense || parsed.Amount <= 0 {
		response.ResError(w, "amount is required")
		return
	}

	if parsed.Amount > shortcutConfirmationThreshold {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":                 false,
			"needs_confirmation": true,
			"amount":             parsed.Amount,
			"category":           parsed.Category,
			"description":        parsed.Description,
		})
		return
	}

	walletID, err := walletSvc.DefaultWalletID()
	if err != nil {
		response.ResError(w, "failed to load default wallet", http.StatusInternalServerError)
		return
	}
	if walletID == "" {
		response.ResError(w, "default wallet is required", http.StatusBadRequest)
		return
	}

	cat, err := categorySvc.FindOrCreate(parsed.Category)
	if err != nil {
		response.ResError(w, "failed to resolve category", http.StatusInternalServerError)
		return
	}

	var categoryID *string
	categoryName := parsed.Category
	if cat != nil {
		categoryID = &cat.ID
		categoryName = cat.Name
	}

	if _, _, err := expenseSvc.CreateFromParsed(parsed, categoryID, walletID, "text"); err != nil {
		response.ResError(w, "failed to create expense", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"ok":                 true,
		"needs_confirmation": false,
		"message":            "\u5df2\u8bb0\u5f55" + text,
		"amount":             parsed.Amount,
		"category":           categoryName,
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
