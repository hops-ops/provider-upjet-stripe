/*
Copyright 2024 The Crossplane Authors.
*/

package clients

import (
	"testing"
)

func TestStripeProviderConfiguration(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "json api_key test", input: `{"api_key":"sk_test_example"}`, want: "sk_test_example"},
		{name: "json STRIPE_API_KEY live", input: `{"STRIPE_API_KEY":"sk_live_example"}`, want: "sk_live_example"},
		{name: "raw test key", input: "sk_test_raw", want: "sk_test_raw"},
		{name: "raw live key with whitespace", input: "  sk_live_raw\n", want: "sk_live_raw"},
		{name: "empty", input: "   ", wantErr: true},
		{name: "json missing key", input: `{"token":"nope"}`, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := stripeProviderConfiguration([]byte(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %#v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got["api_key"] != tc.want {
				t.Fatalf("api_key = %v, want %s", got["api_key"], tc.want)
			}
		})
	}
}
