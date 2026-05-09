.PHONY: build test lint run docker-build helm-lint helm-template clean

BINARY=kube-healthcheck
BUILD_DIR=bin
CHART_DIR=deployments/helm/kube-healthcheck

build:
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/kube-healthcheck/

test:
	go test -v -race -count=1 ./...

lint:
	golangci-lint run ./...

run: build
	./$(BUILD_DIR)/$(BINARY)

docker-build:
	docker build -t $(BINARY):latest -f deployments/Dockerfile .

helm-lint:
	helm lint $(CHART_DIR)

helm-template:
	helm template kube-healthcheck $(CHART_DIR)

helm-install:
	helm upgrade --install kube-healthcheck $(CHART_DIR) --namespace monitoring --create-namespace

clean:
	rm -rf $(BUILD_DIR)
