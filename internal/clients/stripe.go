/*
Copyright 2024 The Crossplane Authors.
*/

// Package clients provides the Stripe API client used by managed resource controllers.
package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/upjet/v2/pkg/terraform"

	clusterv1beta1 "github.com/hops-ops/provider-upjet-stripe/apis/cluster/v1beta1"
	namespacedv1beta1 "github.com/hops-ops/provider-upjet-stripe/apis/namespaced/v1beta1"
)

const (
	errNoProviderConfig     = "no providerConfigRef provided"
	errGetProviderConfig    = "cannot get referenced ProviderConfig"
	errTrackUsage           = "cannot track ProviderConfig usage"
	errExtractCredentials   = "cannot extract credentials"
	errUnmarshalCredentials = "cannot parse Stripe credentials"
	errMissingAPIKey        = "stripe api_key is required"

	keyAPIKey       = "api_key"
	keyStripeAPIKey = "STRIPE_API_KEY"
)

// TerraformSetupBuilder builds a terraform.SetupFn which returns Terraform provider setup configuration.
func TerraformSetupBuilder(version, providerSource, providerVersion string) terraform.SetupFn {
	return func(ctx context.Context, crClient client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{
			Version: version,
			Requirement: terraform.ProviderRequirement{
				Source:  providerSource,
				Version: providerVersion,
			},
		}

		pcSpec, err := resolveProviderConfig(ctx, crClient, mg)
		if err != nil {
			return terraform.Setup{}, errors.Wrap(err, "cannot resolve provider config")
		}

		data, err := resource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, crClient, pcSpec.Credentials.CommonCredentialSelectors)
		if err != nil {
			return ps, errors.Wrap(err, errExtractCredentials)
		}

		cfg, err := stripeProviderConfiguration(data)
		if err != nil {
			return ps, errors.Wrap(err, errUnmarshalCredentials)
		}
		ps.Configuration = cfg
		return ps, nil
	}
}

// stripeProviderConfiguration accepts:
//   - JSON credentials: {"api_key":"sk_test_..."} or {"STRIPE_API_KEY":"sk_live_..."}
//   - a raw Stripe secret key (sk_test_..., sk_live_..., rk_test_..., rk_live_...)
func stripeProviderConfiguration(data []byte) (map[string]any, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, errors.New(errMissingAPIKey)
	}

	if trimmed[0] == '{' {
		creds := map[string]string{}
		if err := json.Unmarshal(trimmed, &creds); err != nil {
			return nil, err
		}
		apiKey := strings.TrimSpace(creds[keyAPIKey])
		if apiKey == "" {
			apiKey = strings.TrimSpace(creds[keyStripeAPIKey])
		}
		if apiKey == "" {
			return nil, errors.New(errMissingAPIKey)
		}
		return map[string]any{keyAPIKey: apiKey}, nil
	}

	apiKey := string(trimmed)
	if apiKey == "" {
		return nil, errors.New(errMissingAPIKey)
	}
	return map[string]any{keyAPIKey: apiKey}, nil
}

func toSharedPCSpec(pc *clusterv1beta1.ProviderConfig) (*namespacedv1beta1.ProviderConfigSpec, error) {
	if pc == nil {
		return nil, nil
	}
	data, err := json.Marshal(pc.Spec)
	if err != nil {
		return nil, err
	}
	var spec namespacedv1beta1.ProviderConfigSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, err
	}
	return &spec, nil
}

func resolveProviderConfig(ctx context.Context, crClient client.Client, mg resource.Managed) (*namespacedv1beta1.ProviderConfigSpec, error) {
	switch m := mg.(type) {
	case resource.LegacyManaged:
		return resolveLegacy(ctx, crClient, m)
	case resource.ModernManaged:
		return resolveModern(ctx, crClient, m)
	default:
		return nil, errors.New("resource is not a managed resource")
	}
}

func resolveLegacy(ctx context.Context, crClient client.Client, mg resource.LegacyManaged) (*namespacedv1beta1.ProviderConfigSpec, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}
	pc := &clusterv1beta1.ProviderConfig{}
	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	t := resource.NewLegacyProviderConfigUsageTracker(crClient, &clusterv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}

	return toSharedPCSpec(pc)
}

func resolveModern(ctx context.Context, crClient client.Client, mg resource.ModernManaged) (*namespacedv1beta1.ProviderConfigSpec, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}

	pcRuntimeObj, err := crClient.Scheme().New(namespacedv1beta1.SchemeGroupVersion.WithKind(configRef.Kind))
	if err != nil {
		return nil, errors.Wrap(err, "unknown GVK for ProviderConfig")
	}
	pcObj, ok := pcRuntimeObj.(client.Object)
	if !ok {
		return nil, errors.New("provider config type is not a client.Object")
	}

	namespace := mg.GetNamespace()
	if configRef.Kind == namespacedv1beta1.ClusterProviderConfigKind {
		namespace = ""
	}
	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name, Namespace: namespace}, pcObj); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	var pcSpec namespacedv1beta1.ProviderConfigSpec
	pcu := &namespacedv1beta1.ProviderConfigUsage{}
	switch pc := pcObj.(type) {
	case *namespacedv1beta1.ProviderConfig:
		pcSpec = pc.Spec
		if pcSpec.Credentials.SecretRef != nil {
			pcSpec.Credentials.SecretRef.Namespace = mg.GetNamespace()
		}
	case *namespacedv1beta1.ClusterProviderConfig:
		pcSpec = pc.Spec
	default:
		return nil, errors.New("unknown provider config type")
	}

	t := resource.NewProviderConfigUsageTracker(crClient, pcu)
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}
	return &pcSpec, nil
}
