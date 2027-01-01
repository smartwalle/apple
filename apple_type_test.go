package apple

import (
	"encoding/json"
	"testing"
)

func TestTransactionUnmarshalCurrencyAndPrice(t *testing.T) {
	raw := []byte(`{
		"transactionId": "1000000123456789",
		"originalTransactionId": "1000000123456789",
		"productId": "com.example.pro",
		"currency": "USD",
		"price": 9990,
		"offerDiscountType": "FREE_TRIAL"
	}`)

	var tx Transaction
	if err := json.Unmarshal(raw, &tx); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if tx.Currency != "USD" {
		t.Fatalf("Currency = %q, want %q", tx.Currency, "USD")
	}
	if tx.Price != 9990 {
		t.Fatalf("Price = %d, want %d", tx.Price, 9990)
	}
	if tx.OfferDiscountType != "FREE_TRIAL" {
		t.Fatalf("OfferDiscountType = %q, want %q", tx.OfferDiscountType, "FREE_TRIAL")
	}
}
