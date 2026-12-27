// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	billingmeter "github.com/hops-ops/provider-upjet-stripe/internal/controller/namespaced/catalog/billingmeter"
	price "github.com/hops-ops/provider-upjet-stripe/internal/controller/namespaced/catalog/price"
	product "github.com/hops-ops/provider-upjet-stripe/internal/controller/namespaced/catalog/product"
	customer "github.com/hops-ops/provider-upjet-stripe/internal/controller/namespaced/customers/customer"
	feature "github.com/hops-ops/provider-upjet-stripe/internal/controller/namespaced/entitlements/feature"
	coupon "github.com/hops-ops/provider-upjet-stripe/internal/controller/namespaced/promotions/coupon"
	promotioncode "github.com/hops-ops/provider-upjet-stripe/internal/controller/namespaced/promotions/promotioncode"
	providerconfig "github.com/hops-ops/provider-upjet-stripe/internal/controller/namespaced/providerconfig"
	shippingrate "github.com/hops-ops/provider-upjet-stripe/internal/controller/namespaced/shipping/shippingrate"
	taxrate "github.com/hops-ops/provider-upjet-stripe/internal/controller/namespaced/tax/taxrate"
	endpoint "github.com/hops-ops/provider-upjet-stripe/internal/controller/namespaced/webhooks/endpoint"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		billingmeter.Setup,
		price.Setup,
		product.Setup,
		customer.Setup,
		feature.Setup,
		coupon.Setup,
		promotioncode.Setup,
		providerconfig.Setup,
		shippingrate.Setup,
		taxrate.Setup,
		endpoint.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		billingmeter.SetupGated,
		price.SetupGated,
		product.SetupGated,
		customer.SetupGated,
		feature.SetupGated,
		coupon.SetupGated,
		promotioncode.SetupGated,
		providerconfig.SetupGated,
		shippingrate.SetupGated,
		taxrate.SetupGated,
		endpoint.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}
