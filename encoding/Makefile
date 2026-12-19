.PHONY: build run test

build:
	@cmake -B build -S .
	@cmake --build build

run: build
	@./build/encoding

test: build
	ctest --test-dir build
