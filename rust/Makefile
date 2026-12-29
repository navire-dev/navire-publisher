.PHONY: all check fmt test clippy build clean

CARGO ?= cargo

all: check build

check: fmt test clippy

fmt:
	@echo "🔎 Checking Rust formatting..."
	@$(CARGO) fmt --all -- --check

test:
	@echo "🧪 Running Rust tests..."
	@$(CARGO) test --all-targets

clippy:
	@echo "🔎 Running Clippy..."
	@$(CARGO) clippy --all-targets --all-features -- -D warnings

build:
	@echo "🔨 Building Rust library..."
	@$(CARGO) build

clean:
	@echo "🧹 Cleaning Rust artifacts..."
	@$(CARGO) clean
