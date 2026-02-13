.PHONY: wasm-build web-dev web-build

wasm-build:
	npm --prefix web run wasm:build

web-dev: wasm-build
	npm --prefix web run dev

web-build: wasm-build
	npm --prefix web run build
