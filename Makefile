PREFIX  ?= /usr
DESTDIR ?=
OUT     := build/root
SHARE   := $(OUT)/usr/share
SHELL_PACKAGE := $(SHARE)/plasma/shells/org.halelinux.desktop

.PHONY: build check install clean generate

build: generate
	@# The defaults: KDE's cascade needs the colours of the scheme in kdeglobals itself, because
	@# programs that start before the session has written them (greeter, first start) read them there.
	cat build/kdeglobals.colors >> $(SHARE)/hale/xdg/kdeglobals
	for m in gece gunduz; do \
		d=$(SHARE)/plasma/look-and-feel/org.halelinux.$$m.desktop; \
		install -d $$d && cp -r lookandfeel/common/. lookandfeel/$$m/. $$d/ || exit 1; \
	done
	install -m644 style/metadata.json style/plasmarc $(SHARE)/plasma/desktoptheme/hale/
	install -d $(SHELL_PACKAGE)/contents
	cp -r shell/. $(SHELL_PACKAGE)/
	@# Plasma looks for update scripts only below the shell's own name.
	ln -s ../../org.kde.plasma.desktop/contents/updates $(SHELL_PACKAGE)/contents/updates
	install -d $(SHARE)/kwin/tabbox/hale && cp -r switcher/. $(SHARE)/kwin/tabbox/hale/
	install -D -m644 defaults/kxmlgui5/dolphin/dolphinui.rc $(SHARE)/kxmlgui5/dolphin/dolphinui.rc
	install -d $(OUT)/usr/libexec/hale
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $(OUT)/usr/libexec/hale/hale-mood ./cmd/hale-mood
	install -D -m644 -t $(OUT)/usr/lib/systemd/user defaults/systemd/hale-*
	@# Linked here for the same reason as hale-flatpak.service below.
	install -d $(OUT)/usr/lib/systemd/user/plasma-core.target.wants
	ln -s ../hale-instructions.service $(OUT)/usr/lib/systemd/user/plasma-core.target.wants/hale-instructions.service
	install -D -m644 -t $(OUT)/usr/lib/systemd/user/plasma-ksplash.service.d defaults/systemd/plasma-ksplash.service.d/hale.conf
	install -D -m644 defaults/fontconfig/09-hale-text.conf $(SHARE)/fontconfig/conf.avail/09-hale-text.conf
	install -d $(OUT)/etc/fonts/conf.d
	ln -s ../../../usr/share/fontconfig/conf.avail/09-hale-text.conf $(OUT)/etc/fonts/conf.d/09-hale-text.conf
	install -D -m644 -t $(SHARE)/hale/flatpak defaults/flatpak/global defaults/flatpak/global-0.2.1
	install -D -m644 defaults/flatpak/hale-flatpak.conf $(OUT)/usr/lib/tmpfiles.d/hale-flatpak.conf
	install -D -m644 defaults/flatpak/hale-flatpak.service $(OUT)/usr/lib/systemd/system/hale-flatpak.service
	@# Linked here and not by a preset: an update has to switch it on as well.
	install -d $(OUT)/usr/lib/systemd/system/multi-user.target.wants
	ln -s ../hale-flatpak.service $(OUT)/usr/lib/systemd/system/multi-user.target.wants/hale-flatpak.service
	install -D -m644 defaults/environment.d/60-hale.conf $(OUT)/usr/lib/environment.d/60-hale.conf
	install -D -m644 defaults/plasma-env/00-hale.sh $(OUT)/etc/xdg/plasma-workspace/env/00-hale.sh

generate:
	rm -rf $(OUT)
	install -d $(SHARE)/hale/xdg && cp -r defaults/xdg/. $(SHARE)/hale/xdg/
	install -d $(OUT)/etc/skel && cp -r defaults/skel/. $(OUT)/etc/skel/
	go run ./tools/halegen -root $(OUT) -kdeglobals build/kdeglobals.colors

check: build
	@test -z "$$(gofmt -l cmd tools tests)" || { echo "gofmt:"; gofmt -l cmd tools tests; exit 1; }
	go vet ./...
	go test ./...
	tests/lint.sh
	@# HALE_TREE is an unpacked system with Plasma, seen from here.
	if [ -n "$(HALE_TREE)" ]; then go run ./tests/keys $(HALE_TREE) $$(find defaults/xdg -type f); fi

install: build
	install -d $(DESTDIR)$(PREFIX) $(DESTDIR)/etc
	cp -a $(OUT)/usr/. $(DESTDIR)$(PREFIX)/
	cp -a $(OUT)/etc/. $(DESTDIR)/etc/

clean:
	rm -rf build
