# The compile stage runs on the BUILD platform and cross-compiles for the target
# (CGO is off), so the Mac runner builds linux/amd64 images without emulation.
# On an amd64 host both platforms are the same and nothing changes.
FROM --platform=$BUILDPLATFORM golang:1.26.12-alpine AS build
ARG TARGETOS=linux
ARG TARGETARCH

WORKDIR /src

# BuildKit cache mounts keep Go's module and build caches on the build host
# between deploys, so a deploy recompiles only the packages that changed instead
# of the whole module graph. They never end up in the image: the output binary
# is identical, just built faster.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
# Only the server ships in the image. (The seed tool runs from its own golang
# container — see the `seed` service in docker-compose.yml — so building it
# here was dead work.)
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot

ENV ADDR=:8080
WORKDIR /

COPY --from=build /out/server /server

EXPOSE 8080
USER nonroot:nonroot

ENTRYPOINT ["/server"]
