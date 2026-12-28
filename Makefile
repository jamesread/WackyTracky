default: generate service frontend

service:
	$(MAKE) -wC service

frontend:
	$(MAKE) -wC frontend ci

generate:
	$(MAKE) -C protocol

docs:
	$(MAKE) -C docs ci
	./docs/node_modules/.bin/antora antora-playbook.yml --to-dir build/site

it: integration-tests

integration-tests:
	$(MAKE) -C integration-tests

test: service
	$(MAKE) -wC service test
	$(MAKE) -wC frontend test

lint: codestyle

codestyle:
	$(MAKE) -wC service codestyle
	$(MAKE) -wC frontend lint

go-tools:
	go install "github.com/bufbuild/buf/cmd/buf"
	go install "github.com/fzipp/gocyclo/cmd/gocyclo"
	go install "github.com/go-critic/go-critic/cmd/gocritic"
	go install "google.golang.org/protobuf/cmd/protoc-gen-go"

certs:
	openssl req -x509 -newkey rsa:4096 -nodes -keyout wt.key -out wt.crt -days 365

# Regenerates README/docs screenshots against a throwaway server with fictional data.
screenshots:
	$(MAKE) -wC var/marketing/screenshots

# PWA icons: icon.svg is a plain-SVG export of the logo; the PNGs are rendered from it.
ICON_SIZES = 72 96 128 144 152 192 384 512
ICON_DIR = frontend/public/icons
LOGO_SVG = var/logo.svg

icons: $(ICON_DIR)/icon.svg $(foreach size,$(ICON_SIZES),$(ICON_DIR)/icon-$(size)x$(size).png)

$(ICON_DIR)/icon.svg: $(LOGO_SVG)
	@mkdir -p $(ICON_DIR)
	inkscape --export-plain-svg --export-filename="$@" "$<"

$(ICON_DIR)/icon-%.png: $(ICON_DIR)/icon.svg
	@size=$$(echo $* | sed 's/x.*//'); \
	inkscape --export-filename="$@" --export-width=$$size --export-height=$$size "$<"

icons-clean:
	rm -f $(foreach size,$(ICON_SIZES),$(ICON_DIR)/icon-$(size)x$(size).png)

.PHONY: default service frontend generate docs integration-tests test lint codestyle go-tools certs screenshots icons icons-clean
