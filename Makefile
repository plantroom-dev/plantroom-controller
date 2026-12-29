.PHONY: build test run backend release release-aarch64 frontend vite ci fmt

install_stamp := frontend/node_modules/.installed
frontend_output := frontend/dist/index.html
frontend_inputs := frontend/index.html frontend/vite.config.ts $(wildcard frontend/tsconfig*.json) $(shell find frontend/src)

build: backend frontend

test:
	cd backend && cargo test

run: build
	./backend/target/debug/plantroom-controller --ui frontend/dist --program local/program -vv

backend:
	cd backend && cargo build

frontend: $(frontend_output)

release: frontend
	cd backend && cargo build --release --target=x86_64-unknown-linux-musl

release-aarch64: frontend
	cd backend && CARGO_TARGET_AARCH64_UNKNOWN_LINUX_MUSL_LINKER=rust-lld cargo build --release --target=aarch64-unknown-linux-musl

vite: ci
	cd frontend && npm run dev

ci: $(install_stamp)

fmt:
	cd backend && cargo fmt

$(install_stamp): frontend/package.json frontend/package-lock.json
	cd frontend && npm ci
	touch $@

$(frontend_output): $(install_stamp) $(frontend_inputs)
	cd frontend && npm run build
