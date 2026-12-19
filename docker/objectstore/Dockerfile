ARG MINIO_COMMIT=9e49d5e7a648f00e26f2246f4dc28e6b07f8c84a

FROM --platform=$BUILDPLATFORM golang:1.24.13-bookworm@sha256:1a6d4452c65dea36aac2e2d606b01b4a029ec90cc1ae53890540ce6173ea77ac AS build
ARG TARGETOS
ARG TARGETARCH
ARG MINIO_RELEASE_TAG=RELEASE.2025-10-15T17-29-55Z
ARG MINIO_COMMIT
ENV GOTOOLCHAIN=local
WORKDIR /src
RUN git clone --depth 1 --branch "$MINIO_RELEASE_TAG" https://github.com/minio/minio . \
    && test "$(git rev-parse HEAD)" = "$MINIO_COMMIT"
RUN version="$(printf '%s' "${MINIO_RELEASE_TAG#RELEASE.}" | awk -F T '{gsub(/-/, ":", $2); print $1 "T" $2}')" \
    && ldflags="$(MINIO_RELEASE=RELEASE go run buildscripts/gen-ldflags.go "$version")" \
    && CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" \
       go build -tags kqueue -trimpath -ldflags "$ldflags" -o /out/minio .

FROM alpine:3.23@sha256:469c9ea410b9215eaee7976ba6c0639039b444be8e5d638f7abbada189971eb2
ARG MINIO_COMMIT
LABEL org.opencontainers.image.source="https://github.com/minio/minio" \
      org.opencontainers.image.revision="$MINIO_COMMIT" \
      org.opencontainers.image.licenses="AGPL-3.0" \
      org.opencontainers.image.title="nammatn-objectstore" \
      org.opencontainers.image.description="Unofficial, unmodified build of MinIO"
RUN apk add --no-cache curl ca-certificates \
    && addgroup -g 10001 minio \
    && adduser -D -u 10001 -G minio minio \
    && mkdir /data \
    && chown 10001:10001 /data
COPY --from=build /out/minio /usr/local/bin/minio
COPY --from=build /src/LICENSE /licenses/MinIO-LICENSE
USER 10001:10001
VOLUME /data
EXPOSE 9000 9001
ENTRYPOINT ["minio"]
