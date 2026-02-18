proto:
	buf generate --template server/buf.gen.yaml
	buf generate --template vue-frontend/buf.gen.yaml

docker-build:
	docker build -t app-backend ./server
	docker build -t app-frontend ./vue-frontend

k8s-apply:
	kubectl apply -f deploy/k8s/
