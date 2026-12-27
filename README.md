# Provider Upjet Stripe

`provider-upjet-stripe` is a [Crossplane](https://crossplane.io/) provider built
with [Upjet](https://github.com/crossplane/upjet). It exposes XRM-conformant
managed resources for Stripe by wrapping the official Terraform provider
[`stripe/stripe`](https://registry.terraform.io/providers/stripe/stripe)
(`github.com/stripe/terraform-provider-stripe`) **v0.2.2**.

That upstream release is a Terraform Plugin SDK v2 provider. Upjet consumes its
schema through the committed `config/schema.json` document (the same schema-based
integration used by other hops-ops Upjet providers). Later Stripe provider
releases moved to the Terraform Plugin Framework; this repository stays on
v0.2.2 as specified for the initial cut.

API groups follow hops-ops Crossplane v2 conventions (`provider-listmonk`):

- Cluster-scoped managed resources: `*.stripe.crossplane.io`
- Namespaced managed resources: `*.stripe.m.crossplane.io`
- Cluster `ProviderConfig`: `stripe.crossplane.io/v1beta1`
- Namespaced `ProviderConfig` and `ClusterProviderConfig`: `stripe.m.crossplane.io/v1beta1`

`provider-upjet-cloudflare` is a family/fork that still uses `*.upbound.io`
groups, so this provider follows the native hops-ops `*.crossplane.io` pattern
instead.

## Getting Started

Install the provider:

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-upjet-stripe
spec:
  package: xpkg.upbound.io/hops-ops/provider-upjet-stripe:v0.1.0
```

### Authentication

The upstream provider authenticates with a Stripe secret API key (`api_key`,
environment variable `STRIPE_API_KEY`). Store that key in a Kubernetes Secret
and point a `ProviderConfig` or `ClusterProviderConfig` at it.

Use a **test-mode** key (`sk_test_...`) while developing. Use a **live-mode**
key (`sk_live_...`) only for production accounts. Restricted keys (`rk_test_...`
/ `rk_live_...`) also work if they grant the permissions the managed resources
need.

JSON credentials (recommended):

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: stripe-creds
  namespace: crossplane-system
type: Opaque
stringData:
  credentials: |
    {
      "api_key": "sk_test_REPLACE_ME"
    }
```

The Secret value may also be the raw key, or JSON keyed as `STRIPE_API_KEY`.

Cluster-scoped ProviderConfig:

```yaml
apiVersion: stripe.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: stripe-creds
      namespace: crossplane-system
      key: credentials
```

Crossplane v2 namespaced ProviderConfig / ClusterProviderConfig examples live
under [`examples/namespaced/providerconfig.yaml`](examples/namespaced/providerconfig.yaml).

## Included resources

Only core SaaS billing resources from v0.2.2 are generated. Each resource has
cluster-scoped and namespaced variants.

| Kind | API group | Terraform resource |
|------|-----------|--------------------|
| `Product` | `catalog.stripe[.m].crossplane.io` | `stripe_product` |
| `Price` | `catalog.stripe[.m].crossplane.io` | `stripe_price` |
| `BillingMeter` | `catalog.stripe[.m].crossplane.io` | `stripe_billing_meter` |
| `Customer` | `customers.stripe[.m].crossplane.io` | `stripe_customer` |
| `Endpoint` | `webhooks.stripe[.m].crossplane.io` | `stripe_webhook_endpoint` |
| `Coupon` | `promotions.stripe[.m].crossplane.io` | `stripe_coupon` |
| `PromotionCode` | `promotions.stripe[.m].crossplane.io` | `stripe_promotion_code` |
| `TaxRate` | `tax.stripe[.m].crossplane.io` | `stripe_tax_rate` |
| `Feature` | `entitlements.stripe[.m].crossplane.io` | `stripe_entitlements_feature` |
| `ShippingRate` | `shipping.stripe[.m].crossplane.io` | `stripe_shipping_rate` |

Cross-resource references:

- `Price.spec.forProvider.productRef` → `Product`
- `Price.spec.forProvider.recurring.meterRef` → `BillingMeter`
- `Coupon.spec.forProvider.appliesTo.productsRefs` → `Product`
- `PromotionCode.spec.forProvider.promotion.couponRef` → `Coupon`
- `PromotionCode.spec.forProvider.customerRef` → `Customer`

Webhook endpoints export the signing secret (`whsec_...`) into
`spec.writeConnectionSecretToRef` under the key `secret`. Stripe returns that
value only at creation time.

### Not included in v0.2.2

These resources are **not** in `stripe/terraform-provider-stripe` v0.2.2, so
they are not generated here:

- Billing Portal Configurations (`stripe_billing_portal_configuration` appears in later provider releases)
- Subscriptions (`stripe_subscription` appears in later provider releases)

v0.2.2 also ships preview v2 billing resources (`stripe_v2_billing_*`) and
`stripe_v2_core_event_destination`. Those are omitted to keep the first cut
small and avoid brittle codegen on preview APIs.

### Adding more resources

1. Confirm the Terraform resource exists in `config/schema.json` for v0.2.2
   (or bump `TERRAFORM_PROVIDER_VERSION` and regenerate the schema).
2. Add the resource name to `ExternalNameConfigs` in `config/provider.go`.
3. Add an `AddResourceConfigurator` that sets `ShortGroup`, `Kind`, and any
   `References`.
4. Run `make generate`.
5. Add an example manifest under `examples/`.

## Examples

- [`examples/providerconfig/`](examples/providerconfig/) — Secret + cluster ProviderConfig
- [`examples/namespaced/`](examples/namespaced/) — namespaced catalog, customers, promotions, webhooks, tax, entitlements
- [`examples/cluster/`](examples/cluster/) — cluster-scoped Product

## Developing

```console
make submodules
make generate
go test ./...
go build ./...
```

Run against a Kubernetes cluster:

```console
make run
```

## Report a Bug

Open an [issue](https://github.com/hops-ops/provider-upjet-stripe/issues).
