package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aididalam/llmexpensetracker/internal/domain"
	"github.com/aididalam/llmexpensetracker/internal/llm"
	"github.com/aididalam/llmexpensetracker/internal/service"
	apimiddleware "github.com/aididalam/llmexpensetracker/internal/transport/http/middleware"
)

const (
	testShortcutToken = "test-shortcut-token"
	lunchText         = "\u5348\u996d28\u5143"
	foodCategory      = "\u9910\u996e"
	lunchSubcategory  = "\u5348\u996d"
	electronics       = "\u7535\u5b50\u4ea7\u54c1"
	accessories       = "\u914d\u4ef6"
)

func TestShortcutExpenseCorrectTokenCanAccess(t *testing.T) {
	harness := newShortcutTestHarness(&llm.ParsedExpense{
		IsExpense:       true,
		Amount:          28,
		Category:        foodCategory,
		Subcategory:     lunchSubcategory,
		Description:     "Lunch",
		TransactionType: "expense",
	})

	rr := harness.post(t, testShortcutToken, `{"text":"\u5348\u996d28\u5143"}`)

	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", rr.Code, http.StatusCreated, rr.Body.String())
	}
	if harness.expenses.created == 0 {
		t.Fatal("expense was not saved")
	}
}

func TestShortcutExpenseMissingTokenReturns401(t *testing.T) {
	harness := newShortcutTestHarness(validParsedExpense())

	rr := harness.post(t, "", `{"text":"\u5348\u996d28\u5143"}`)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusUnauthorized)
	}
	if harness.expenses.created != 0 {
		t.Fatal("expense was saved")
	}
}

func TestShortcutExpenseWrongTokenReturns401(t *testing.T) {
	harness := newShortcutTestHarness(validParsedExpense())

	rr := harness.post(t, "wrong-token", `{"text":"\u5348\u996d28\u5143"}`)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusUnauthorized)
	}
	if harness.expenses.created != 0 {
		t.Fatal("expense was saved")
	}
}

func TestShortcutExpenseMalformedAuthorizationReturns401(t *testing.T) {
	harness := newShortcutTestHarness(validParsedExpense())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/shortcut/expense", bytes.NewBufferString(`{"text":"\u5348\u996d28\u5143"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Token "+testShortcutToken)

	rr := httptest.NewRecorder()
	harness.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusUnauthorized)
	}
	if harness.expenses.created != 0 {
		t.Fatal("expense was saved")
	}
}

func TestShortcutExpenseEmptyTextReturns400AndDoesNotSave(t *testing.T) {
	harness := newShortcutTestHarness(validParsedExpense())

	rr := harness.post(t, testShortcutToken, `{"text":"   "}`)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusBadRequest)
	}
	if harness.provider.calls != 0 {
		t.Fatal("LLM provider was called")
	}
	if harness.expenses.created != 0 {
		t.Fatal("expense was saved")
	}
}

func TestShortcutExpenseUnclearAmountReturns400AndDoesNotSave(t *testing.T) {
	harness := newShortcutTestHarness(&llm.ParsedExpense{
		IsExpense:       true,
		Amount:          0,
		Category:        foodCategory,
		Subcategory:     lunchSubcategory,
		Description:     "Lunch",
		TransactionType: "expense",
	})

	rr := harness.post(t, testShortcutToken, `{"text":"\u5348\u996d"}`)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusBadRequest)
	}
	if harness.expenses.created != 0 {
		t.Fatal("expense was saved")
	}
}

func TestShortcutExpenseParsesLunchWithMockLLM(t *testing.T) {
	harness := newShortcutTestHarness(&llm.ParsedExpense{
		IsExpense:       true,
		Amount:          28,
		Category:        foodCategory,
		Subcategory:     lunchSubcategory,
		Description:     "Lunch",
		TransactionType: "expense",
	})

	rr := harness.post(t, testShortcutToken, `{"text":"\u5348\u996d28\u5143"}`)

	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", rr.Code, http.StatusCreated, rr.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["ok"] != true {
		t.Fatalf("ok = %v, want true", body["ok"])
	}
	if body["amount"] != float64(28) {
		t.Fatalf("amount = %v, want 28", body["amount"])
	}
	if body["category"] != foodCategory {
		t.Fatalf("category = %v, want %s", body["category"], foodCategory)
	}
	if harness.expenses.created != 1 {
		t.Fatalf("saved expenses = %d, want 1", harness.expenses.created)
	}
	if harness.provider.lastMessage != lunchText {
		t.Fatalf("LLM message = %q, want %q", harness.provider.lastMessage, lunchText)
	}
}

func TestShortcutExpenseOver500NeedsConfirmationAndDoesNotSave(t *testing.T) {
	harness := newShortcutTestHarness(&llm.ParsedExpense{
		IsExpense:       true,
		Amount:          650,
		Category:        electronics,
		Subcategory:     accessories,
		Description:     "Electronics",
		TransactionType: "expense",
	})

	rr := harness.post(t, testShortcutToken, `{"text":"\u4e70\u914d\u4ef6650\u5143"}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rr.Code, http.StatusOK, rr.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["needs_confirmation"] != true {
		t.Fatalf("needs_confirmation = %v, want true", body["needs_confirmation"])
	}
	if body["amount"] != float64(650) {
		t.Fatalf("amount = %v, want 650", body["amount"])
	}
	if harness.expenses.created != 0 {
		t.Fatal("expense was saved")
	}
}

func validParsedExpense() *llm.ParsedExpense {
	return &llm.ParsedExpense{
		IsExpense:       true,
		Amount:          28,
		Category:        foodCategory,
		Subcategory:     lunchSubcategory,
		Description:     "Lunch",
		TransactionType: "expense",
	}
}

type shortcutTestHarness struct {
	handler  http.Handler
	provider *fakeShortcutLLM
	expenses *fakeShortcutExpenseRepo
}

func newShortcutTestHarness(parsed *llm.ParsedExpense) *shortcutTestHarness {
	provider := &fakeShortcutLLM{parsed: parsed}
	categories := &fakeShortcutCategoryRepo{
		byName: map[string]*domain.Category{
			foodCategory: {ID: "cat-food", UserID: domain.DefaultUserID, Name: foodCategory},
			electronics:  {ID: "cat-electronics", UserID: domain.DefaultUserID, Name: electronics},
		},
	}
	expenses := &fakeShortcutExpenseRepo{}
	wallets := &fakeShortcutWalletRepo{
		wallets: []*domain.Wallet{{ID: "wallet-cash", UserID: domain.DefaultUserID, Name: "Cash", AccountType: "cash", IsActive: true}},
	}

	shortcutHandler := NewShortcutHandler(
		provider,
		service.NewCategoryService(categories),
		service.NewExpenseService(expenses),
		service.NewWalletService(wallets),
	)

	handler := apimiddleware.DefaultUser(
		apimiddleware.ShortcutAuth(testShortcutToken)(
			http.HandlerFunc(shortcutHandler.CreateExpense),
		),
	)

	return &shortcutTestHarness{handler: handler, provider: provider, expenses: expenses}
}

func (h *shortcutTestHarness) post(t *testing.T, token, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/shortcut/expense", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rr := httptest.NewRecorder()
	h.handler.ServeHTTP(rr, req)
	return rr
}

type fakeShortcutLLM struct {
	parsed      *llm.ParsedExpense
	calls       int
	lastMessage string
}

func (f *fakeShortcutLLM) ParseExpense(ctx context.Context, message string, categories []string, defaultCurrency string) (*llm.ParsedExpense, *llm.Usage, error) {
	f.calls++
	f.lastMessage = message
	return f.parsed, nil, nil
}

type fakeShortcutCategoryRepo struct {
	byName map[string]*domain.Category
}

func (r *fakeShortcutCategoryRepo) FindAll(userID string) ([]*domain.Category, error) {
	categories := make([]*domain.Category, 0, len(r.byName))
	for _, cat := range r.byName {
		categories = append(categories, cat)
	}
	return categories, nil
}

func (r *fakeShortcutCategoryRepo) FindByName(userID, name string) (*domain.Category, error) {
	return r.byName[name], nil
}

func (r *fakeShortcutCategoryRepo) FindByID(userID, id string) (*domain.Category, error) {
	for _, cat := range r.byName {
		if cat.ID == id {
			return cat, nil
		}
	}
	return nil, nil
}

func (r *fakeShortcutCategoryRepo) Create(cat *domain.Category) error {
	r.byName[cat.Name] = cat
	return nil
}

func (r *fakeShortcutCategoryRepo) Update(cat *domain.Category) error { return nil }

func (r *fakeShortcutCategoryRepo) SoftDelete(userID, id string) error { return nil }

type fakeShortcutExpenseRepo struct {
	created int
	last    *domain.Expense
}

func (r *fakeShortcutExpenseRepo) Create(e *domain.Expense, walletID string, walletBankDebitCardID *string) error {
	r.created++
	r.last = e
	return nil
}

func (r *fakeShortcutExpenseRepo) FindAll(userID string, filters domain.ExpenseFilters) ([]*domain.Expense, error) {
	return nil, nil
}

func (r *fakeShortcutExpenseRepo) FindAllWithCategory(userID string, filters domain.ExpenseFilters) ([]*domain.ExpenseWithCategory, error) {
	return nil, nil
}

func (r *fakeShortcutExpenseRepo) FindByID(userID, id string) (*domain.Expense, error) {
	return nil, nil
}

func (r *fakeShortcutExpenseRepo) Update(e *domain.Expense) error { return nil }

func (r *fakeShortcutExpenseRepo) SoftDelete(userID, id string) error { return nil }

func (r *fakeShortcutExpenseRepo) MonthlySummary(userID string, year, month int) (*domain.MonthlySummary, error) {
	return nil, nil
}

func (r *fakeShortcutExpenseRepo) MonthlyTotal(userID string, year, month int) (float64, error) {
	return 0, nil
}

func (r *fakeShortcutExpenseRepo) SpentByCategoryForMonth(userID string, year, month int) (map[string]float64, error) {
	return nil, nil
}

type fakeShortcutWalletRepo struct {
	wallets []*domain.Wallet
}

func (r *fakeShortcutWalletRepo) List(userID string) ([]*domain.Wallet, error) {
	return r.wallets, nil
}

func (r *fakeShortcutWalletRepo) ListWithBalances(userID string) ([]*domain.WalletWithBalance, error) {
	return nil, nil
}

func (r *fakeShortcutWalletRepo) FindByID(userID, id string) (*domain.Wallet, error) {
	for _, wallet := range r.wallets {
		if wallet.ID == id {
			return wallet, nil
		}
	}
	return nil, errors.New("wallet not found")
}

func (r *fakeShortcutWalletRepo) Create(w *domain.Wallet) error { return nil }

func (r *fakeShortcutWalletRepo) Update(w *domain.Wallet) error { return nil }

func (r *fakeShortcutWalletRepo) Deactivate(userID, id string) error { return nil }

func (r *fakeShortcutWalletRepo) GetBankDetails(walletID string) (*domain.WalletBank, error) {
	return nil, nil
}

func (r *fakeShortcutWalletRepo) UpsertBankDetails(bank *domain.WalletBank) error { return nil }

func (r *fakeShortcutWalletRepo) GetDebitCards(walletID string) ([]*domain.WalletDebitCard, error) {
	return nil, nil
}

func (r *fakeShortcutWalletRepo) AddDebitCard(card *domain.WalletDebitCard) error { return nil }

func (r *fakeShortcutWalletRepo) CreateInternalTransaction(tx *domain.WalletInternalTransaction) error {
	return nil
}

func (r *fakeShortcutWalletRepo) SoftDeleteExpenseTransaction(expenseID string) error { return nil }

func (r *fakeShortcutWalletRepo) GetBalance(userID, walletID string) (float64, error) {
	return 0, nil
}

func (r *fakeShortcutWalletRepo) MonthlyIncomeTotal(userID string, year, month int) (float64, error) {
	return 0, nil
}
