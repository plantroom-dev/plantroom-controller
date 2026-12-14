.PHONY: build test run backend frontend vite ci

install_stamp := frontend/node_modules/.installed
frontend_output := frontend/dist/index.html
frontend_inputs := frontend/index.html frontend/vite.config.ts $(wildcard frontend/tsconfig*.json) $(shell find frontend/src)

build: backend frontend

test:
	cd backend && cargo test

run: build
	cd backend && cargo run --profile release -- --ui ../frontend/dist --program ../local/program

backend:
	cd backend && cargo build --profile release

frontend: $(frontend_output)

vite: ci
	cd frontend && npm run dev

ci: $(install_stamp)

$(install_stamp): frontend/package.json frontend/package-lock.json
	cd frontend && npm ci
	touch $@

$(frontend_output): $(install_stamp) $(frontend_inputs)
	cd frontend && npm run build
