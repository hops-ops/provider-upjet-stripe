/*
Copyright 2024 The Crossplane Authors.
*/

package config

import (
	"testing"
)

func TestWebhookEndpointConnectionDetails(t *testing.T) {
	t.Parallel()

	got, err := webhookEndpointConnectionDetails(map[string]any{
		"secret": "whsec_test_example",
		"url":    "https://example.com",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got["secret"]) != "whsec_test_example" {
		t.Fatalf("secret = %q, want whsec_test_example", got["secret"])
	}

	empty, err := webhookEndpointConnectionDetails(map[string]any{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("expected no connection details, got %#v", empty)
	}
}

func TestIncludedResourcesHaveExternalNames(t *testing.T) {
	t.Parallel()

	if len(ExternalNameConfigs) != 10 {
		t.Fatalf("expected 10 curated resources, got %d", len(ExternalNameConfigs))
	}
	for _, name := range []string{
		"stripe_product",
		"stripe_price",
		"stripe_billing_meter",
		"stripe_customer",
		"stripe_webhook_endpoint",
		"stripe_coupon",
		"stripe_promotion_code",
		"stripe_tax_rate",
		"stripe_entitlements_feature",
		"stripe_shipping_rate",
	} {
		if _, ok := ExternalNameConfigs[name]; !ok {
			t.Errorf("missing external name config for %s", name)
		}
	}
}
