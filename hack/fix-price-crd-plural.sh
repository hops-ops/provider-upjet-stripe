#!/usr/bin/env bash
# controller-gen/flect leaves Kind Price with plural "price".
# Kubernetes CRDs should use the conventional plural "prices".
set -euo pipefail

shopt -s nullglob
for f in package/crds/*price.yaml package/crds/*prices.yaml; do
  sed -i \
    -e 's/plural: price$/plural: prices/' \
    -e 's/name: price\.catalog\./name: prices.catalog./' \
    "$f"
done

if [ -f package/crds/catalog.stripe.crossplane.io_price.yaml ]; then
  mv package/crds/catalog.stripe.crossplane.io_price.yaml package/crds/catalog.stripe.crossplane.io_prices.yaml
fi
if [ -f package/crds/catalog.stripe.m.crossplane.io_price.yaml ]; then
  mv package/crds/catalog.stripe.m.crossplane.io_price.yaml package/crds/catalog.stripe.m.crossplane.io_prices.yaml
fi
