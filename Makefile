APP := dist/Levacloud Gateway.app
APPS ?= /Applications
BINDIR ?= $(HOME)/.local/bin

.PHONY: app test install
app:
	@mkdir -p "$(APP)/Contents/MacOS" "$(APP)/Contents/Resources"
	go build -trimpath -o "$(APP)/Contents/MacOS/levacloud" .
	cp macos/Info.plist "$(APP)/Contents/Info.plist"
	cp macos/Gateway.icns "$(APP)/Contents/Resources/Gateway.icns"
	codesign --force --sign - "$(APP)"
test:
	go test -race ./...
install: app
	@mkdir -p "$(APPS)" "$(BINDIR)"
	ditto "$(APP)" "$(APPS)/Levacloud Gateway.app"
	ln -sfn "$(APPS)/Levacloud Gateway.app/Contents/MacOS/levacloud" "$(BINDIR)/levacloud"
