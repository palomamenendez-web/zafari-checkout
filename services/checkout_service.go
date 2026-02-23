package services

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/yuno/zafari-checkout/data"
)

// Sentinel errors for typed error handling in the controller layer.
var (
	ErrSessionNotFound  = errors.New("session not found")
	ErrSessionExpired   = errors.New("session expired")
	ErrSessionCompleted = errors.New("session already completed")
)

// SessionStatus represents the lifecycle state of a checkout session.
type SessionStatus string

const (
	StatusPending   SessionStatus = "PENDING"
	StatusCompleted SessionStatus = "COMPLETED"
	StatusExpired   SessionStatus = "EXPIRED"
)

// CheckoutSession represents a rate-locked checkout with a frozen conversion.
// Sessions have a TTL (default 15 min) after which the locked rate expires.
type CheckoutSession struct {
	ID              string
	Status          SessionStatus
	Product         data.Product
	PaymentCurrency string
	Conversion      *ConversionResult
	CreatedAt       time.Time
	ExpiresAt       time.Time
	TransactionID   string
	CompletedAt     time.Time
}

// CheckoutService manages the checkout session lifecycle:
// create (lock rates) → get (check status) → pay (complete) or expire.
type CheckoutService struct {
	mu            sync.RWMutex
	sessions      map[string]*CheckoutSession
	conversionSvc *ConversionService
	sessionTTL    time.Duration
}

func NewCheckoutService(conversionSvc *ConversionService, sessionTTL time.Duration) *CheckoutService {
	return &CheckoutService{
		sessions:      make(map[string]*CheckoutSession),
		conversionSvc: conversionSvc,
		sessionTTL:    sessionTTL,
	}
}

// CreateSession creates a new checkout session by converting the product's
// price into the payment currency at the current rate. The rate is locked
// for the session's TTL.
func (s *CheckoutService) CreateSession(product *data.Product, paymentCurrency, markupPercent string) (*CheckoutSession, error) {
	amount, err := decimal.NewFromString(product.Price)
	if err != nil {
		return nil, fmt.Errorf("invalid product price: %s", product.Price)
	}

	conversion, err := s.conversionSvc.Convert(amount, product.Currency, paymentCurrency, markupPercent)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	session := &CheckoutSession{
		ID:              uuid.New().String(),
		Status:          StatusPending,
		Product:         *product,
		PaymentCurrency: paymentCurrency,
		Conversion:      conversion,
		CreatedAt:       now,
		ExpiresAt:       now.Add(s.sessionTTL),
	}

	s.mu.Lock()
	s.sessions[session.ID] = session
	s.mu.Unlock()

	return session, nil
}

// GetSession retrieves a session by ID, automatically marking it as expired
// if the TTL has elapsed.
func (s *CheckoutService) GetSession(id string) (*CheckoutSession, error) {
	s.mu.RLock()
	session, ok := s.sessions[id]
	s.mu.RUnlock()

	if !ok {
		return nil, ErrSessionNotFound
	}

	// Auto-expire pending sessions past their TTL
	if session.Status == StatusPending && time.Now().After(session.ExpiresAt) {
		s.mu.Lock()
		session.Status = StatusExpired
		s.mu.Unlock()
	}

	return session, nil
}

// Pay completes a pending checkout session, simulating a successful payment.
// Returns typed errors for not-found, expired, or already-completed sessions.
func (s *CheckoutService) Pay(sessionID string) (*CheckoutSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, ok := s.sessions[sessionID]
	if !ok {
		return nil, ErrSessionNotFound
	}

	if session.Status == StatusCompleted {
		return nil, ErrSessionCompleted
	}

	if session.Status == StatusExpired || time.Now().After(session.ExpiresAt) {
		session.Status = StatusExpired
		return nil, ErrSessionExpired
	}

	// Simulate successful payment
	session.Status = StatusCompleted
	session.TransactionID = fmt.Sprintf("txn_%s", uuid.New().String()[:8])
	session.CompletedAt = time.Now()

	return session, nil
}
