# Makefile to build dmxlights.

GO111MODULE = on
COVERAGE = -coverprofile=../c.out -covermode=atomic
SHELL := /usr/bin/env bash
VERSION := 4.0
BUILD_FILE := .build_number
GOPATH := $(shell go env GOPATH)

# Create .build_number starting at 0 if it doesn't exist yet
$(BUILD_FILE):
	@echo 0 > $(BUILD_FILE)

.PHONY: build bump

bump: $(BUILD_FILE)
	@expr $$(cat $(BUILD_FILE)) + 1 > $(BUILD_FILE)

# Set Architecture
ARCH ?= $(shell uname -m)
export CGO_ENABLED = 1

ifeq ($(ARCH),arm64)
	export GOARCH = arm64
	export GOHOSTARCH = arm64
	export MACOSX_DEPLOYMENT_TARGET = 26.0
	export PKG_CONFIG_PATH = /opt/homebrew/lib/pkgconfig
	export CGO_CFLAGS = -I/opt/homebrew/include
	export CGO_LDFLAGS = -L/opt/homebrew/lib -mmacosx-version-min=26.0 -Wl,-no_warn_duplicate_libraries
else ifeq ($(ARCH),x86_64)
	export GOARCH = amd64
	export GOHOSTARCH = amd64
	export MACOSX_DEPLOYMENT_TARGET = 10.15
	export PKG_CONFIG_PATH = /usr/local/lib/pkgconfig
	export CGO_CFLAGS = -I/usr/local/include
	export CGO_LDFLAGS = -L/usr/local/lib -mmacosx-version-min=10.15
else
	$(error Unknown Architecture: $(ARCH))
endif

# The name of the application
APP_NAME = dmxlights
# The bundle / app ID for the app
APP_ID = com.github.dhowlett99.dmxlights
# This is the CN from the code signing cert
CERT = dmxlights

.PHONY: all legacy legacy-test test legacy-build clean init dep build legacy-deploy installer certificate deploy release

all: test build deploy

legacy: legacy-test legacy-build legacy-deploy

legacy-test:
	go test --tags legacy $$(go list ./...) $(COVERAGE)

test:
	go test $$(go list ./...) $(COVERAGE)

legacy-build:
	go build --tags legacy dmxlights.go

clean:
	go clean -cache

init:
	rm -rf go.mod go.sum
	go mod init
	go mod tidy

dep:
	rm -rf go.mod go.sum
	go mod init
	go mod tidy

build: bump
	$(eval BUILD := $(shell cat $(BUILD_FILE)))
	echo "Version ${VERSION} Build ${BUILD}"
	go mod tidy
	go build dmxlights.go

legacy-deploy:
	rm -rf dmxlights.app/
	$(GOPATH)/bin/fyne package --appVersion 2.0 --id $(APP_ID) -os darwin -icon dmxlights.png --tags legacy
	cp Default_Project.yaml dmxlights.app/Contents/Resources/
	cp sequences.yaml dmxlights.app/Contents/Resources/
	cp dmxlights.png dmxlights.app/Contents/Resources/
	cp *.json dmxlights.app/Contents/Resources/

installer:
	go install fyne.io/tools/cmd/fyne@latest

certificate:
	# Clean out configuration files and existing certificate.
	rm -rf dmxlights.csr dmxlights.rsa dmxlights.crt
	- security delete-certificate -c $(CERT) "$(HOME)/Library/Keychains/login.keychain-db"
	# Generate private key.
	openssl genrsa -out dmxlights.rsa 2048
	# Create signing request and generate certificate.
	openssl req -x509 -new -nodes -key dmxlights.rsa -config code_sign_csr.conf -subj "/CN=$(CERT)" -days 3650 -out dmxlights.crt -extensions v3_ca -extensions codesign_reqext
	# Import private key into login keychain and allow codesign without password prompts.
	security import dmxlights.rsa -k "$(HOME)/Library/Keychains/login.keychain-db" -T /usr/bin/codesign
	# Trust certificate in login keychain (prompts once via macOS GUI dialog).
	security add-trusted-cert -r trustRoot -k "$(HOME)/Library/Keychains/login.keychain-db" dmxlights.crt
	# Unlock partition list for codesign using login keychain password.
	@read -s -p "Enter macOS login password to authorize codesign: " KEYCHAIN_PASS; echo ""; \
	security set-key-partition-list -S apple-tool:,apple:,codesign: -s -k "$$KEYCHAIN_PASS" "$(HOME)/Library/Keychains/login.keychain-db"


deploy: installer
	@security find-identity -v -p codesigning | grep -q '"$(CERT)"' || $(MAKE) certificate
	$(eval BUILD := $(shell cat $(BUILD_FILE)))
	echo "Version ${VERSION} Build ${BUILD}"	
	rm -rf dmxlights.app/
	$(GOPATH)/bin/fyne package --appVersion $(VERSION) -appBuild $(BUILD) --id $(APP_ID) -os darwin -icon dmxlights.png -use-raw-icon
	# fix the Info.plist
	./fix.sh dmxlights.app/Contents/Info.plist > /tmp/file
	mv /tmp/file dmxlights.app/Contents/Info.plist
	mkdir -p dmxlights.app/Contents/Resources/projects
	cp projects/Default.yaml dmxlights.app/Contents/Resources/projects
	- ./deploy_presets.sh
	cp groups.yaml dmxlights.app/Contents/Resources/
	cp sequences.yaml dmxlights.app/Contents/Resources/
	cp dmxlights.png dmxlights.app/Contents/Resources/
	cp labels.yaml dmxlights.app/Contents/Resources/
	cp Credits.html dmxlights.app/Contents/Resources/
	# sign the app after all resources are copied:
	codesign --force --deep --entitlements entitlements.plist --verbose=2 --options runtime --sign $(CERT) -i $(APP_ID) $(APP_NAME).app


release: deploy
	$(eval BUILD := $(shell cat $(BUILD_FILE)))
	$(eval DMG_NAME := $(APP_NAME)-$(VERSION)-build$(BUILD).dmg)
	rm -rf /tmp/$(APP_NAME)_dmg $(DMG_NAME)
	mkdir -p /tmp/$(APP_NAME)_dmg
	cp -R $(APP_NAME).app /tmp/$(APP_NAME)_dmg/
	ln -s /Applications /tmp/$(APP_NAME)_dmg/Applications
	hdiutil create -volname "$(APP_NAME) $(VERSION)" -srcfolder /tmp/$(APP_NAME)_dmg -ov -format UDZO $(DMG_NAME)
	rm -rf /tmp/$(APP_NAME)_dmg
	codesign --force --sign $(CERT) $(DMG_NAME)
	@echo "Created $(DMG_NAME)"




# FTDI EEPROM Serial Number Programming Targets
# Usage:
#   make ftdi-scan                 # Check connected USB serial chips & Product IDs
#   make ftdi-flash SERIAL=DMX00001  # Program single connected FTDI card

SERIAL ?= DMX00001
PID    ?= 0x6001

.PHONY: ftdi-deps ftdi-scan ftdi-flash

ftdi-deps:
	@command -v ftdi_eeprom >/dev/null 2>&1 || { \
		echo "Installing libftdi via Homebrew..."; \
		brew install libftdi; \
	}

ftdi-scan:
	@echo "=== Connected USB Serial Devices ==="
	@ls -1 /dev/cu.usbserial* 2>/dev/null || echo "No /dev/cu.usbserial* devices found"
	@echo ""
	@echo "=== USB Hardware Info ==="
	@system_profiler SPUSBDataType | grep -A 12 -i "FT232\|FTDI\|USB Serial\|UART" || true

ftdi-flash: ftdi-deps
	@COUNT=$$(ls -1 /dev/cu.usbserial* 2>/dev/null | wc -l | tr -d ' '); \
	if [ "$$COUNT" -eq "0" ]; then \
		echo "Error: No FTDI device connected. Plug in ONE card and retry."; \
		exit 1; \
	elif [ "$$COUNT" -gt "1" ]; then \
		echo "Error: Multiple USB serial devices detected ($$COUNT). Unplug all except ONE card first!"; \
		ls -1 /dev/cu.usbserial*; \
		exit 1; \
	fi
	@echo "Generating temporary EEPROM config for serial=$(SERIAL) (PID=$(PID))..."
	@printf 'vendor_id=0x0403\nproduct_id=$(PID)\nmanufacturer="dmxlights"\nproduct="OpenDMX Interface"\nserial="$(SERIAL)"\nuse_serial=true\nmax_power=100\n' > /tmp/ftdi_$(SERIAL).conf
	@echo "Flashing EEPROM (requires sudo to access USB device)..."
	sudo ftdi_eeprom --flash-eeprom /tmp/ftdi_$(SERIAL).conf
	@rm -f /tmp/ftdi_$(SERIAL).conf
	@echo ""
	@echo "Done! Unplug the FTDI card, plug it back in, and run 'make ftdi-scan' to verify."

