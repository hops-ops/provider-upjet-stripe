# Contributing

## How-To

### Getting Started

1. Clone the repository.
2. Run `make submodules` to initialize the submodules.
3. Run `make create-secret-yaml` to create the secret yaml file.
4. Fix the configuration of `./examples/providerconfig/secret.yaml` manifest.
5. Run `make k-apply-requires` to apply the required resources.

### Add new resource

1. Open `config/provider.go`.
   1. Add the Terraform resource name to `ExternalNameConfigs`.
   2. Add an `AddResourceConfigurator` call that sets `ShortGroup`, `Kind`, and any `References`.
2. Run `make generate` to generate the new resource configuration.
3. Run `make k-apply-crds` to apply the new CRDs.

See the README for the list of upstream resources that are currently omitted.
