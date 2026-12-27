# Changelog

## v0.0.1

Initial release — Upjet-generated Crossplane provider for Stripe.

Resources (cluster-scoped + namespaced variants of each):

- `catalog.stripe.crossplane.io.Product`
- `catalog.stripe.crossplane.io.Price`
- `catalog.stripe.crossplane.io.BillingMeter`
- `customers.stripe.crossplane.io.Customer`
- `webhooks.stripe.crossplane.io.Endpoint`
- `promotions.stripe.crossplane.io.Coupon`
- `promotions.stripe.crossplane.io.PromotionCode`
- `tax.stripe.crossplane.io.TaxRate`
- `entitlements.stripe.crossplane.io.Feature`
- `shipping.stripe.crossplane.io.ShippingRate`

Generated from `stripe/terraform-provider-stripe v0.2.2` via Upjet v2.
