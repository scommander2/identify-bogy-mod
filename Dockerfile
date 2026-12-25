# BuildKit runs the test and build stages in parallel. "artifact" needs all of
# them, so nothing reaches dist/ unless every test passes.
FROM alpine:3.22 AS export-test
RUN apk add --no-cache lua5.1 lua5.1-socket
WORKDIR /dcs
COPY dcs/ .
RUN lua5.1 test/options_test.lua && lua5.1 test/export_test.lua && touch /passed

FROM golang:1.27.1 AS source
WORKDIR /src
COPY client/go.mod client/go.sum ./
RUN go mod download
COPY client/ .
# No cgo: the Linux binary is static, so it does not depend on the distro's glibc.
# Three stages compile at once, so limit each one to a few CPUs.
ENV CGO_ENABLED=0 GOARCH=amd64 GOFLAGS=-p=3

FROM source AS client-test
RUN --mount=type=cache,target=/root/.cache/go-build go vet ./... && go test ./... && touch /passed

FROM source AS build-linux
COPY VERSION /VERSION
RUN --mount=type=cache,target=/root/.cache/go-build \
    GOOS=linux go build -trimpath -ldflags="-s -w -X id_bogy/internal/version.Version=$(tr -d '[:space:]' < /VERSION)" -o /out/linux/ . ./tools/fakesender

FROM source AS build-windows
COPY VERSION /VERSION
RUN --mount=type=cache,target=/root/.cache/go-build \
    GOOS=windows go vet ./... && \
    GOOS=windows go build -trimpath -ldflags="-s -w -X id_bogy/internal/version.Version=$(tr -d '[:space:]' < /VERSION)" -o /out/windows/ . ./tools/fakesender

FROM alpine:3.22 AS collect
COPY --from=export-test /passed /checks/export
COPY --from=client-test /passed /checks/client
COPY --from=build-linux /out/ /out/
COPY --from=build-windows /out/ /out/

# The license of id_bogy, copyrights of DCS World and the operating systems, then notices of the open-source software compiled into the client.
FROM source AS licenses
COPY LICENSE /LICENSE
RUN { printf '===== id_bogy =====\n\n'; cat /LICENSE; \
      printf '\n===== DCS World, Windows and Ubuntu =====\n\n'; \
      echo "DCS World: Copyright (c) Eagle Dynamics. All rights reserved."; \
      echo "Windows: Copyright (c) Microsoft Corporation. All rights reserved."; \
      echo "Ubuntu: Copyright (c) Canonical Ltd. All rights reserved."; \
      echo "id_bogy is an unofficial add-on for DCS World. It is not made or endorsed by any of these companies,"; \
      echo "and this package contains none of their software."; \
      printf '\nid_bogy contains the following open-source software.\n'; \
      printf '\n===== Go %s =====\n\n' "$(go env GOVERSION)"; cat "$(go env GOROOT)/LICENSE"; \
      for os in windows linux; do \
        GOOS=$os go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' .; \
      done | sort -u | while read -r path version dir; do \
        printf '\n===== %s %s =====\n\n' "$path" "$version"; cat "$dir/LICENSE" || exit 1; \
      done; } > /licenses.txt

# The release note: the section of doc/changes.md for the version in VERSION.
# Fails if there is no such section. Also puts the version, without a "v", in the DCS plugin.
FROM alpine:3.22 AS release-note
WORKDIR /release
COPY VERSION doc/changes.md dcs/Mods/Services/Id_Bogy/entry.lua ./
RUN set -e; version=$(tr -d '[:space:]' < VERSION); \
    echo "$version" | grep -qE '^v?[0-9]+(\.[0-9]+)*$' || { echo "VERSION must hold a version such as v1.2.3"; exit 1; }; \
    sed "s/^\( *version = \)\"[^\"]*\"/\1\"${version#v}\"/" entry.lua > /entry.lua; \
    grep -qF "version = \"${version#v}\"," /entry.lua; \
    awk -v heading="## $version" '/^## / { on = ($0 == heading); next } on' changes.md > section.md; \
    grep -q '[^[:space:]]' section.md || { echo "doc/changes.md has no section for $version"; exit 1; }; \
    { printf '# id_bogy %s release note\n' "$version"; sed 's/^###/##/' section.md; } > /release_note.md

# PDF versions of the guides and the release note. Each guide names the other by its PDF file.
FROM alpine:3.22 AS pdfs
RUN apk add --no-cache pandoc-cli weasyprint font-dejavu
WORKDIR /pdfs
COPY doc/install_client.md doc/install_dcs_script.md doc/guide.css ./
COPY --from=release-note /release_note.md ./
RUN set -e; for name in install_client install_dcs_script release_note; do \
      sed 's/\(install_[a-z_]*\)\.md/\1.pdf/g' $name.md | \
        pandoc -f gfm -t html5 -s --metadata lang=en --metadata pagetitle="$(sed -n '1s/^# //p' $name.md)" \
          --css guide.css -o $name.html; \
      weasyprint $name.html $name.pdf; \
      test -s $name.pdf; \
    done

# The zip for users. It takes named files only: no tester, source code or build scripts.
FROM alpine:3.22 AS package
RUN apk add --no-cache zip
WORKDIR /pkg/id_bogy
COPY --from=collect /out/windows/id_bogy.exe windows/
COPY --from=collect /out/linux/id_bogy linux/
COPY dcs/Scripts dcs/Scripts
COPY dcs/Mods dcs/Mods
COPY --from=release-note /entry.lua dcs/Mods/Services/Id_Bogy/
COPY doc/install_client.md doc/install_dcs_script.md ./
COPY --from=pdfs /pdfs/install_client.pdf /pdfs/install_dcs_script.pdf /pdfs/release_note.pdf ./
COPY --from=licenses /licenses.txt .
COPY --from=release-note /release_note.md .
RUN cd /pkg && zip -qr /id_bogy.zip id_bogy

FROM scratch AS artifact
COPY --from=collect /out/ /
COPY --from=package /id_bogy.zip /
COPY --from=release-note /release_note.md /
COPY --from=pdfs /pdfs/release_note.pdf /
