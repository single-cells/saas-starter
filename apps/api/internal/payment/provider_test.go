package payment

import (
	"context"
	"testing"
)

func TestMockProviderCreatesPendingCheckout(t *testing.T) {
	provider := MockProvider{AppURL: "https://app.example.com"}
	session, err := provider.CreateCheckout(context.Background(), CheckoutRequest{
		TransactionID: "transaction-id",
		WorkspaceID:   "workspace-id",
		PlanCode:      "pro",
		AmountCents:   9900,
		Currency:      "CNY",
	})
	if err != nil {
		t.Fatal(err)
	}
	if session.Status != "pending" {
		t.Fatalf("unexpected status: %s", session.Status)
	}
	if session.CheckoutURL != "https://app.example.com/settings/billing?transaction=transaction-id" {
		t.Fatalf("unexpected checkout URL: %s", session.CheckoutURL)
	}
}
