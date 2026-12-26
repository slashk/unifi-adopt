.DEFAULT_GOAL := help
.PHONY: help release snapshot build readme test dep

help: ## Show this list of targets
	@awk -F ':.*## ' '/^[a-zA-Z_-]+:.*## / {printf "%-10s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

release: test ## Run the tests, then publish the current git tag with GoReleaser
	goreleaser release --clean --config=.goreleaser.yml

snapshot: ## Build binaries for all platforms into dist/ without publishing
	goreleaser build --config=.goreleaser.yml --snapshot --clean

build: ## Build unifi-adopt for this machine
	go build .

readme: build snapshot ## Regenerate README.md from the program output (macOS arm64 only)
	echo "# unifi-adopt\n" > README.md
	echo "## Usage" >> README.md
	echo "" >> README.md
	echo "\`\`\`bash" >> README.md
	./unifi-adopt -h >> README.md
	echo "\`\`\`" >> README.md
	echo "" >> README.md
	echo "### version" >> README.md
	echo "" >> README.md
	echo "\`\`\`bash" >> README.md
	./dist/unifi-adopt_darwin_arm64_v8.0/unifi-adopt version >> README.md 2>&1
	echo "\`\`\`" >> README.md

test: ## Run the tests with coverage (written to cov.xml)
	go test -coverprofile=cov.xml -v . ./cmd/

dep: ## Update all Go dependencies and tidy go.mod
	# go get -u github.com/golang/lint/golint
	# go get -u github.com/opennota/check/cmd/aligncheck
	# go get -u github.com/opennota/check/cmd/structcheck
	# go get -u github.com/opennota/check/cmd/varcheck
	go get -u
	go mod tidy
