# Jumpman Junior, ported to Go.
#
#   make rom      assemble jumpman-junior.asm; regenerate the embedded ROM
#                 and the Go constants for its symbols
#   make run      play
#   make test     run the tests (the comparison tests need coleco-bios.rom)
#   make remade   write Jumpman Junior Remade's cartridge file (package remade)
#   make windows  build jumpman.exe for Windows
#   ./release.sh  build a release's archives, and publish them if asked

SJASMPLUS ?= sjasmplus
BIOS      ?= $(CURDIR)/coleco-bios.rom
BUILD     := build

.PHONY: rom run test windows linux remade

rom:
	@mkdir -p $(BUILD)
	cd $(BUILD) && $(SJASMPLUS) --nologo --msg=war --sym=symbols.txt ../jumpman-junior.asm
	cp $(BUILD)/reassembled.rom internal/rom/jumpman-junior.rom
	go run ./cmd/symbols $(BUILD)/symbols.txt | gofmt > internal/sym/sym.go

run:
	go run ./cmd/jumpman

remade:
	go run ./cmd/remade

# The tests that need the BIOS dump fail without it, rather than being
# skipped as go test alone skips them.
test:
	JUMPMAN_BIOS=$(BIOS) JUMPMAN_REQUIRE_BIOS=1 go test ./...

linux:
	@mkdir -p $(BUILD)
	go build -o $(BUILD)/jumpman ./cmd/jumpman

windows:
	@mkdir -p $(BUILD)
	GOOS=windows GOARCH=amd64 go build -ldflags=-H=windowsgui -o $(BUILD)/jumpman.exe ./cmd/jumpman
