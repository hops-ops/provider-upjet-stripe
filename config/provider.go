/*
Copyright 2024 The Crossplane Authors.
*/

package config

import (
	// Note(turkenh): we are importing this to embed provider schema document
	_ "embed"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

const (
	resourcePrefix = "stripe"
	modulePath     = "github.com/hops-ops/provider-upjet-stripe"
)

//go:embed schema.json
var providerSchema string

//go:embed provider-metadata.yaml
var providerMetadata string

// ExternalNameConfigs contains all external name configurations for this
// provider.
//
// stripe/terraform-provider-stripe v0.2.2 assigns every included resource ID
// on the Stripe API at create time. Callers cannot supply those IDs, so
// IdentifierFromProvider is the correct mapping: Upjet copies the Terraform
// ID into crossplane.io/external-name after create.
var ExternalNameConfigs = map[string]ujconfig.ExternalName{
	"stripe_product":              ujconfig.IdentifierFromProvider,
	"stripe_price":                ujconfig.IdentifierFromProvider,
	"stripe_billing_meter":        ujconfig.IdentifierFromProvider,
	"stripe_customer":             ujconfig.IdentifierFromProvider,
	"stripe_webhook_endpoint":     ujconfig.IdentifierFromProvider,
	"stripe_coupon":               ujconfig.IdentifierFromProvider,
	"stripe_promotion_code":       ujconfig.IdentifierFromProvider,
	"stripe_tax_rate":             ujconfig.IdentifierFromProvider,
	"stripe_entitlements_feature": ujconfig.IdentifierFromProvider,
	"stripe_shipping_rate":        ujconfig.IdentifierFromProvider,
}

func newProvider(rootGroup string) *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithRootGroup(rootGroup),
		ujconfig.WithIncludeList(ExternalNameConfigured()),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
		),
	)

	configureResources(pc)
	pc.ConfigureResources()
	return pc
}

func configureResources(pc *ujconfig.Provider) {
	pc.AddResourceConfigurator("stripe_product", func(r *ujconfig.Resource) {
		r.ShortGroup = "catalog"
		r.Kind = "Product"
	})

	pc.AddResourceConfigurator("stripe_price", func(r *ujconfig.Resource) {
		r.ShortGroup = "catalog"
		r.Kind = "Price"
		r.References["product"] = ujconfig.Reference{
			TerraformName: "stripe_product",
		}
		r.References["recurring.meter"] = ujconfig.Reference{
			TerraformName: "stripe_billing_meter",
		}
	})

	pc.AddResourceConfigurator("stripe_billing_meter", func(r *ujconfig.Resource) {
		r.ShortGroup = "catalog"
		r.Kind = "BillingMeter"
	})

	pc.AddResourceConfigurator("stripe_entitlements_feature", func(r *ujconfig.Resource) {
		r.ShortGroup = "entitlements"
		r.Kind = "Feature"
	})

	pc.AddResourceConfigurator("stripe_customer", func(r *ujconfig.Resource) {
		r.ShortGroup = "customers"
		r.Kind = "Customer"
	})

	pc.AddResourceConfigurator("stripe_webhook_endpoint", func(r *ujconfig.Resource) {
		r.ShortGroup = "webhooks"
		r.Kind = "Endpoint"
		r.Sensitive.AdditionalConnectionDetailsFn = webhookEndpointConnectionDetails
	})

	pc.AddResourceConfigurator("stripe_coupon", func(r *ujconfig.Resource) {
		r.ShortGroup = "promotions"
		r.Kind = "Coupon"
		r.References["applies_to.products"] = ujconfig.Reference{
			TerraformName: "stripe_product",
		}
	})

	pc.AddResourceConfigurator("stripe_promotion_code", func(r *ujconfig.Resource) {
		r.ShortGroup = "promotions"
		r.Kind = "PromotionCode"
		r.References["promotion.coupon"] = ujconfig.Reference{
			TerraformName: "stripe_coupon",
		}
		r.References["customer"] = ujconfig.Reference{
			TerraformName: "stripe_customer",
		}
	})

	pc.AddResourceConfigurator("stripe_tax_rate", func(r *ujconfig.Resource) {
		r.ShortGroup = "tax"
		r.Kind = "TaxRate"
	})

	pc.AddResourceConfigurator("stripe_shipping_rate", func(r *ujconfig.Resource) {
		r.ShortGroup = "shipping"
		r.Kind = "ShippingRate"
	})
}

func webhookEndpointConnectionDetails(attrs map[string]any) (map[string][]byte, error) {
	details := map[string][]byte{}
	if secret, ok := attrs["secret"].(string); ok && secret != "" {
		details["secret"] = []byte(secret)
	}
	return details, nil
}

// GetProvider returns cluster-scoped provider configuration.
func GetProvider() *ujconfig.Provider {
	return newProvider("stripe.crossplane.io")
}

// GetProviderNamespaced returns namespaced MR provider configuration
// (Crossplane v2).
func GetProviderNamespaced() *ujconfig.Provider {
	return newProvider("stripe.m.crossplane.io")
}
