.PHONY: all check test syntax package cov clean

NODE ?= node
NPM ?= npm
NPM_CACHE ?= /tmp/navire-publisher-npm-cache

all: check package

check: syntax test

test:
	@echo "🧪 Running JavaScript tests..."
	@$(NPM) test

syntax:
	@echo "🔎 Checking JavaScript syntax..."
	@find . -path './node_modules' -prune -o -name '*.js' -type f -exec $(NODE) --check {} \;

package:
	@echo "📦 Checking package contents..."
	@NPM_CONFIG_CACHE=$(NPM_CACHE) $(NPM) pack --dry-run >/dev/null

cov:
	@echo "🧪 Running JavaScript tests with coverage..."
	@$(NODE) --test --experimental-test-coverage

clean:
	@echo "🧹 Cleaning generated JavaScript artifacts..."
	@rm -rf coverage
