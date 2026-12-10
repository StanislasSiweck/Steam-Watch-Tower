FROM --platform=$BUILDPLATFORM golang:1.26-alpine@sha256:7092ef53ed1c692a612acc4547cd4f7779deff8936f5e12bd0da12e61fc06b95 AS build
WORKDIR /src

# Dependencies first: this layer stays cached as long as go.mod and go.sum don't change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
ARG COMMIT=unknown

RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath \
        -ldflags="-s -w -X watch_tower/pkg/vars.Version=$VERSION -X watch_tower/pkg/vars.Commit=$COMMIT" \
        -o /out/watch_tower .

# Final stage: the binary alone on distroless (CA certificates and tzdata included,
# no shell, no package manager).
FROM gcr.io/distroless/static:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/watch_tower /watch_tower
ENTRYPOINT ["/watch_tower"]
