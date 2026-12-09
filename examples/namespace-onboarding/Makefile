CLUSTER            ?= xrd-gen-demo
CROSSPLANE_VERSION ?= 2.5.0
# Crossplane 2.5 CRDs use CEL rules on a field named `function`, a CEL reserved
# word that older API servers reject. Older k3d releases default to k3s v1.31.
K3S_IMAGE          ?= rancher/k3s:v1.35.11-k3s1
XRD_GEN_VERSION    ?= v0.1.0

OS         := $(shell uname -s | tr A-Z a-z)
ARCH       := $(shell uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')
XRD_GEN    := $(CURDIR)/bin/xrd-gen
XRD_GEN_URL     := https://github.com/crossplane-contrib/xrd-gen/releases/download/$(XRD_GEN_VERSION)/
KUBECONFIG := $(CURDIR)/.kubeconfig
KUBECTL    := kubectl --kubeconfig $(KUBECONFIG)

export KUBECONFIG
export AWS_ACCESS_KEY_ID     := 123456789012
export AWS_SECRET_ACCESS_KEY := test
export AWS_DEFAULT_REGION    := us-east-1

.PHONY: up
up: cluster robotocore crossplane packages ## Create everything the demo needs

.PHONY: cluster
cluster: ## Create a k3d cluster
	k3d cluster create $(CLUSTER) --image $(K3S_IMAGE) --wait --kubeconfig-update-default=false --no-lb \
		--port "4566:30566@server:0:direct" \
		--k3s-arg "--disable=traefik,servicelb,metrics-server@server:0" \
		--k3s-arg "--kubelet-arg=eviction-hard=imagefs.available<1Gi,nodefs.available<1Gi@server:0"
	k3d kubeconfig get $(CLUSTER) > $(KUBECONFIG)
	env -u KUBECONFIG k3d kubeconfig merge $(CLUSTER) --kubeconfig-merge-default --kubeconfig-switch-context

.PHONY: robotocore
robotocore: ## Run Robotocore in the cluster
	$(KUBECTL) apply -f manifests/robotocore.yaml
	$(KUBECTL) -n kube-system rollout restart deployment/coredns
	$(KUBECTL) -n kube-system rollout status deployment/coredns --timeout=10m
	$(KUBECTL) -n robotocore rollout status deployment/robotocore --timeout=10m

.PHONY: crossplane
crossplane: ## Install Crossplane
	helm repo add crossplane-stable https://charts.crossplane.io/stable --force-update
	helm upgrade --install crossplane crossplane-stable/crossplane \
		--version $(CROSSPLANE_VERSION) --namespace crossplane-system --create-namespace --wait

.PHONY: packages
packages: ## Install the AWS providers and composition functions
	$(KUBECTL) apply -f crossplane/functions.yaml -f crossplane/providers.yaml
	$(KUBECTL) wait functions.pkg.crossplane.io,providers.pkg.crossplane.io --all --for=condition=Healthy --timeout=10m
	$(KUBECTL) wait crd/clusterproviderconfigs.aws.m.upbound.io --for=condition=Established --timeout=5m
	until $(KUBECTL) apply -f crossplane/providerconfig.yaml --request-timeout=30s; do sleep 5; done

$(XRD_GEN):
	mkdir -p $(dir $@)
	curl -fsSL -o $@ $(XRD_GEN_URL)xrd-gen_$(OS)_$(ARCH)
	echo "$$(curl -fsSL $(XRD_GEN_URL)xrd-gen_$(OS)_$(ARCH).sha256)  $@" | shasum -a 256 -c -
	chmod +x $@

.PHONY: xrd-gen
xrd-gen: $(XRD_GEN) ## Download the xrd-gen release binary into ./bin

.PHONY: generate
generate: $(XRD_GEN) ## Generate the XRD and DeepCopy methods from the Go types
	$(XRD_GEN) go:xrd --input-path ./api/v1alpha1 --output-path ./crossplane/xrds --header-file ./hack/boilerplate.go.txt

.PHONY: build
build: ## Build the Go code
	go build ./...

.PHONY: test
test: ## Run the Go tests
	go test ./...

.PHONY: apply
apply: ## Apply the XRD and the composition
	$(KUBECTL) apply -f crossplane/xrds/ -f crossplane/composition.yaml
	$(KUBECTL) wait xrd --all --for=condition=Established --timeout=2m

.PHONY: run
run: ## Run the controller against the cluster
	go run ./controller

.PHONY: onboard
onboard: ## Create the example namespaces
	$(KUBECTL) apply -f manifests/namespaces.yaml

.PHONY: aws
aws: ## Show what was created in Robotocore
	for region in us-east-1 us-west-2 eu-west-1; do \
		aws --endpoint-url http://localhost:4566 --region $$region s3 ls; \
	done
	aws --endpoint-url http://localhost:4566 iam list-users --query 'Users[].Arn' --output table

.PHONY: reset
reset: ## Undo the demo but keep the cluster, Crossplane and Robotocore (stop make run first)
	$(KUBECTL) delete -f manifests/namespaces.yaml --ignore-not-found --timeout=5m
	$(KUBECTL) delete -f crossplane/composition.yaml --ignore-not-found
	$(KUBECTL) delete xrd servicestorages.platform.example.org --ignore-not-found --timeout=2m
	rm -rf crossplane/xrds api/v1alpha1/zz_generated.*

.PHONY: down
down: ## Delete the cluster
	-env -u KUBECONFIG k3d cluster delete $(CLUSTER)
	rm -f $(KUBECONFIG)

.PHONY: help
help:
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "%-12s %s\n", $$1, $$2}'
