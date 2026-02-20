# docker-build:
# 	docker build -t app-backend ./server
# 	docker build -t app-frontend ./vue-frontend

# k8s-apply:
# 	kubectl apply -f deploy/k8s/


# Variables
BUF_BIN := $(shell which buf)
GO_GEN_DIR := server/gen
TS_GEN_DIR := vue-frontend/src/gen

.PHONY: all
all: clean generate

## help: Show this help message
.PHONY: help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' |  sed -e 's/^/ /'

## generate: Regenerate all Go and TypeScript code from proto files
.PHONY: generate
generate:
	@echo "--- Generating Go code ---"
	$(BUF_BIN) generate --template server/buf.gen.yaml
	@echo "--- Generating TypeScript code ---"
	$(BUF_BIN) generate --template vue-frontend/buf.gen.yaml
	@echo "Generation complete."

## clean: Remove all generated files
.PHONY: clean
clean:
	@echo "--- Cleaning generated files ---"
	rm -rf $(GO_GEN_DIR)/*
	rm -rf $(TS_GEN_DIR)/*
	@echo "Clean complete."

## lint: Lint the protobuf files
.PHONY: lint
lint:
	$(BUF_BIN) lint

## format: Format the protobuf files
.PHONY: format
format:
	$(BUF_BIN) format -w

deploy:
	kubectl create namespace app --dry-run=client -o yaml | kubectl apply -f -
	kubectl apply -f k8s/

kube-backend:
	kubectl port-forward svc/backend 8080:8080 -n app
	
kube-frontend:
	kubectl port-forward svc/frontend 3000:80 -n app
