.PHONY: build dev run tidy

BINARY := bin/mgl-gen
ROOT   := $(shell pwd)

# 一条命令：前端构建 + 打进二进制
build: web-build build-go
	@echo "==> OK: $(BINARY) (内嵌 Web UI)"

web-install:
	cd web && npm install

web-build: web-install
	cd web && npm run build
	rm -rf internal/webui/dist && mkdir -p internal/webui/dist
	cp -r web/dist/* internal/webui/dist/

build-go:
	go build -o $(BINARY) ./cmd/mgl-gen/

# 开发：API(8090) + Vite(5173)，Ctrl+C 同停
dev:
	@bash scripts/dev.sh

# 生产：内嵌 UI，仅 8090
run: build
	./$(BINARY)

tidy:
	go mod tidy
