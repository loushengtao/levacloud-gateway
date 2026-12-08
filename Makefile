APP := dist/Pigeon.app
APPS ?= /Applications
BINDIR ?= $(HOME)/.local/bin
SIGN_ID ?= -
NOTARY_PROFILE ?= leos-notary
SIGN_FLAGS := --force --options runtime $(if $(filter -,$(SIGN_ID)),,--timestamp)
.PHONY: app notarize test install
app:
	@mkdir -p "$(APP)/Contents/MacOS" "$(APP)/Contents/Resources"
	MACOSX_DEPLOYMENT_TARGET=13.0 CGO_CFLAGS="-O2 -mmacosx-version-min=13.0" CGO_LDFLAGS="-O2 -mmacosx-version-min=13.0" go build -trimpath -o "$(APP)/Contents/MacOS/pigeon" .
	cp macos/Info.plist "$(APP)/Contents/Info.plist"
	sh macos/build-icons.sh "$(APP)/Contents/Resources"
	codesign $(SIGN_FLAGS) --sign "$(SIGN_ID)" "$(APP)"
	codesign --verify --deep --strict "$(APP)"
notarize: app
	@rm -f dist/Pigeon-notary.zip
	ditto -c -k --sequesterRsrc --keepParent "$(APP)" dist/Pigeon-notary.zip
	xcrun notarytool submit dist/Pigeon-notary.zip --keychain-profile "$(NOTARY_PROFILE)" --wait
	xcrun stapler staple "$(APP)"
	spctl --assess --type execute -vv "$(APP)"
	@rm -f dist/Pigeon-notary.zip
test:
	go test -race ./...
install: app
	@mkdir -p "$(APPS)" "$(BINDIR)"
	ditto "$(APP)" "$(APPS)/Pigeon.app"
	ln -sfn "$(APPS)/Pigeon.app/Contents/MacOS/pigeon" "$(BINDIR)/pigeon"
	ln -sfn "$(APPS)/Pigeon.app/Contents/MacOS/pigeon" "$(BINDIR)/levacloud"
