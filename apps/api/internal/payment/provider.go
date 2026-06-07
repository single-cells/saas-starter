package payment

import (
	"context"
	"fmt"
)

type CheckoutRequest struct {
	TransactionID string
	WorkspaceID   string
	PlanCode      string
	AmountCents   int
	Currency      string
	ReturnURL     string
}

type CheckoutSession struct {
	ProviderReference string `json:"providerReference"`
	CheckoutURL       string `json:"checkoutUrl"`
	Status            string `json:"status"`
}

type Provider interface {
	Name() string
	CreateCheckout(context.Context, CheckoutRequest) (CheckoutSession, error)
}

type MockProvider struct {
	AppURL string
}

func (MockProvider) Name() string { return "mock" }

func (p MockProvider) CreateCheckout(_ context.Context, request CheckoutRequest) (CheckoutSession, error) {
	if request.TransactionID == "" {
		return CheckoutSession{}, fmt.Errorf("transaction id is required")
	}
	return CheckoutSession{
		ProviderReference: "mock_" + request.TransactionID,
		CheckoutURL:       p.AppURL + "/settings/billing?transaction=" + request.TransactionID,
		Status:            "pending",
	}, nil
}
