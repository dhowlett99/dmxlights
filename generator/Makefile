.PHONY: fixtures split-fixtures install-fixtures test-fixtures clean-fixtures

# Destination directories for dmxlights single-fixture templates
APP_FIXTURES_DIR := /Applications/dmxlights.app/Contents/Resources/fixturesLibrary
LOCAL_FIXTURES_DIR := $(HOME)/.dmxlights/fixturesLibrary

# Generate the 100-fixture fixtures.yaml in the project root
fixtures:
	go run gen_fixtures.go

# Split fixtures.yaml into individual bare YAML files inside ./fixturesLibrary/
split-fixtures: fixtures
	go run split_fixtures.go

# Install the split fixture YAML files into the local config and macOS app bundle (if present)
install-fixtures: split-fixtures
	mkdir -p "$(LOCAL_FIXTURES_DIR)"
	cp -f fixturesLibrary/*.yaml "$(LOCAL_FIXTURES_DIR)/"
	@if [ -d "/Applications/dmxlights.app/Contents/Resources" ]; then \
		mkdir -p "$(APP_FIXTURES_DIR)"; \
		cp -f fixturesLibrary/*.yaml "$(APP_FIXTURES_DIR)/"; \
		echo "Installed 100 fixtures to $(LOCAL_FIXTURES_DIR) and $(APP_FIXTURES_DIR)"; \
	else \
		echo "Installed 100 fixtures to $(LOCAL_FIXTURES_DIR)"; \
	fi

# Generate fixtures.yaml and run the icon/YAML validation tests
test-fixtures: fixtures
	go test -v ./pkg/icons -run TestFixturesYAMLGobosResolve

# Remove generated fixtures.yaml and split fixture files
clean-fixtures:
	rm -f fixtures.yaml
	rm -rf fixturesLibrary
