# Namespace onboarding

Every namespace labelled `platform.example.org/onboard: "true"` gets its own S3
bucket and IAM user. Nobody knows ahead of time how many
namespaces there will be, so a controller creates one `ServiceStorage` XR per
namespace, and a function-hcl composition turns each XR into a `Bucket` and a
`User`.

The Go types in `api/v1alpha1` are the only source of the API. xrd-gen
generates the XRD and the DeepCopy methods from them, so the generated files
are not committed.

```
api/v1alpha1/          Go types with +xrd-gen markers
controller/            controller-runtime controller that creates the XRs
crossplane/            composition, functions, providers and ProviderConfig
manifests/             example namespaces and Robotocore
```

AWS is emulated by [Robotocore](https://github.com/robotocore/robotocore),
running in a [k3d](https://k3d.io) cluster. Its port is mapped to
`localhost:4566` for the AWS CLI.

## Prerequisites

Docker, k3d, kubectl, Helm, Go 1.27.5 or later, the AWS CLI and curl.

The cluster runs k3s v1.35 (`K3S_IMAGE` in the Makefile) whatever k3d's
default is, because Crossplane 2.5 needs a newer Kubernetes than older k3d
releases ship.

## Before the demo

These steps take a few minutes, so run them ahead of time.

```shell
make up        # k3d cluster, Robotocore, Crossplane, providers and functions
make xrd-gen   # download the xrd-gen release binary into ./bin
go mod download
```

`make up` also adds the cluster to your default kubeconfig and switches the
current context to `k3d-xrd-gen-demo`. Use two terminals, both in this directory.

## Demo

### 1. The Go types

Open `api/v1alpha1/servicestorage_types.go`. The markers carry what ends up in
the XRD: a max length on `serviceName`, an enum and a default on `region`, and
print columns for `kubectl get`.

### 2. The controller doesn't compile yet

```shell
make build
```

```
*ServiceStorage does not implement "k8s.io/apimachinery/pkg/runtime".Object (missing method DeepCopyObject)
```

controller-runtime only accepts types that implement `runtime.Object`, and
nothing has generated the DeepCopy methods yet.

### 3. Generate the XRD and DeepCopy methods

```shell
./bin/xrd-gen go:xrd --input-path ./api/v1alpha1 --output-path ./crossplane/xrds \
    --header-file ./hack/boilerplate.go.txt
```

`make generate` runs the same command. Show the output:

- `crossplane/xrds/servicestorage.yaml`
- `api/v1alpha1/zz_generated.deepcopy.go`
- `api/v1alpha1/zz_generated.deepcopy_test.go`

```shell
make build test
```

### 4. Apply the XRD and the composition

```shell
make apply
```

### 5. Run the controller

In the second terminal:

```shell
make run
```

### 6. Onboard namespaces

```shell
make onboard
kubectl get servicestorages -A
```

`checkout` and `payments` get an XR, and `scratch` doesn't, because it has no
onboarding label. `payments` sets its region with the
`platform.example.org/region` annotation; `checkout` uses the default.

```shell
kubectl get managed -A
make aws
```

Once the managed resources are ready, the buckets and users show up in
Robotocore, and the XR status has the bucket ARN.

### Run it again

Stop `make run`, then:

```shell
make reset
```

This deletes the namespaces (and with them the XRs, buckets and users), the
composition, the XRD and the generated files. The cluster, Crossplane, the
providers and Robotocore stay up.

### Clean up

```shell
make down
```
