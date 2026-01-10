IMAGE_NAME := notion-remover
IMAGE_TAG := v1.1.0
KIND_NAME := mdview-dev

.PHONY: build push load run clean

build:
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) .

load: build
	kind load docker-image $(IMAGE_NAME):$(IMAGE_TAG) -n $(KIND_NAME)

run:
	docker compose up --build

clean:
	docker compose down
	docker rmi $(IMAGE_NAME):$(IMAGE_TAG) || true
