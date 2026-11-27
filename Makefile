APP := dist/Pigeon.app
APPS ?= /Applications
BINDIR ?= $(HOME)/.local/bin
SIGN_ID ?= -
.PHONY: app test install
app:
	@mkdir -p "$(APP)/Contents/MacOS" "$(APP)/Contents/Resources"
	MACOSX_DEPLOYMENT_TARGET=13.0 CGO_CFLAGS="-O2 -mmacosx-version-min=13.0" CGO_LDFLAGS="-O2 -mmacosx-version-min=13.0" go build -trimpath -o "$(APP)/Contents/MacOS/pigeon" .
	cp macos/Info.plist "$(APP)/Contents/Info.plist"
	sh macos/build-icons.sh "$(APP)/Contents/Resources"
	codesign --force --options runtime --sign "$(SIGN_ID)" "$(APP)"
	codesign --verify --deep --strict "$(APP)"
test:
	go test -race ./...
install: app
	@mkdir -p "$(APPS)" "$(BINDIR)"
	ditto "$(APP)" "$(APPS)/Pigeon.app"
	ln -sfn "$(APPS)/Pigeon.app/Contents/MacOS/pigeon" "$(BINDIR)/pigeon"
	ln -sfn "$(APPS)/Pigeon.app/Contents/MacOS/pigeon" "$(BINDIR)/levacloud"
