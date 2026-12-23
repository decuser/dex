# dex. Portable between GNU make and BSD make: the shell does the work.
# Binaries are static and carry the version from the nearest tag.

BINARY = dex
DIST = dist
RELEASES = releases
PLATFORMS = linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 freebsd/amd64
VERSION = `git describe --tags --always --dirty 2>/dev/null || echo dev`
BUILD = go build -trimpath -ldflags "-X main.version=$$version"

.PHONY: all check dist release baseline git-gc clean

# dex for this machine.
all:
	@version=$(VERSION); CGO_ENABLED=0 $(BUILD) -o $(BINARY) . && \
	echo "Built $(BINARY) $$version"

# Vet and test.
check:
	@go vet ./...
	@go test ./...

# Every platform, tested first, into an emptied dist. Stops at the first failure.
dist: check
	@rm -rf $(DIST)
	@mkdir -p $(DIST)
	@version=$(VERSION); for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		echo "$$os/$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch \
		$(BUILD) -o $(DIST)/$(BINARY)-$$version-$$os-$$arch . || exit 1; \
	done
	@ls -l $(DIST)

# From a committed tree: dist, copied into releases beside the earlier ones.
release:
	@git diff --quiet HEAD || { echo "dex: uncommitted changes: commit them, then make release" >&2; exit 1; }
	@$(MAKE) dist
	@mkdir -p $(RELEASES)
	@cp $(DIST)/* $(RELEASES)/
	@echo "Copied to $(RELEASES)/"

# Archive the tree with its Git history in the parent directory, named from
# the nearest tag. Builds are left out.
baseline:
	@version=$(VERSION); project=`basename "$$PWD"`; \
	out=../$$project-baseline-$$version.tar.gz; \
	tar -czf "$$out" --exclude="$$project/$(BINARY)" --exclude="$$project/$(DIST)" \
		--exclude="$$project/$(RELEASES)" -C .. "$$project" && \
	gzip -t "$$out" && echo "Created $$out"

# Expire reflogs and prune unreachable objects, then repack. Unreachable
# commits are gone afterwards.
git-gc:
	@git reflog expire --expire=now --expire-unreachable=now --all
	@git gc --prune=now

# Remove what all and dist build; releases stay.
clean:
	@rm -f $(BINARY)
	@rm -rf $(DIST)
