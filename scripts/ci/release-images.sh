#!/usr/bin/env bash
# Build, check and publish the two release images for one commit.
#   release-images.sh build    build both images and save them to IMAGE_ARCHIVE
#   release-images.sh publish  load IMAGE_ARCHIVE, check it, push both SHA tags
# `build` runs repository code, so it must never receive registry credentials.
# `publish` runs none: it only pushes images whose labels match this CI run.
set -Eeuo pipefail

: "${RELEASE_SHA:?RELEASE_SHA must be the full commit SHA}"
: "${IMAGE_ARCHIVE:?IMAGE_ARCHIVE must be a path for the saved images}"
: "${SOURCE_REPO:?SOURCE_REPO must be owner/repo}"
: "${BUILD_ID:?BUILD_ID is required}"
: "${BUILD_ATTEMPT:?BUILD_ATTEMPT is required}"
REGISTRY="${REGISTRY:-ghcr.io/santhoshbalaji}"
BACKEND="$REGISTRY/nammatn-backend:$RELEASE_SHA"
FRONTEND="$REGISTRY/nammatn-frontend:$RELEASE_SHA"

die() { echo "release images: $*" >&2; exit 1; }
[[ "$RELEASE_SHA" =~ ^[0-9a-f]{40}$ ]] || die "invalid RELEASE_SHA"
[[ "$BUILD_ID" =~ ^[0-9]+$ && "$BUILD_ATTEMPT" =~ ^[1-9][0-9]*$ ]] || die "invalid run ID or attempt"

build_image() { # tag, then docker build arguments
  local tag="$1"; shift
  docker buildx build --platform linux/amd64 --pull --load --provenance=false --sbom=false \
    --label "org.opencontainers.image.revision=$RELEASE_SHA" \
    --label "org.opencontainers.image.source=https://github.com/$SOURCE_REPO" \
    --label "io.nammatn.source-repo=$SOURCE_REPO" \
    --label "io.nammatn.release=true" \
    --label "io.nammatn.build-id=$BUILD_ID" \
    --label "io.nammatn.build-attempt=$BUILD_ATTEMPT" \
    -t "$tag" "$@"
}

check_images() {
  local ref got
  local want="linux/amd64 $RELEASE_SHA https://github.com/$SOURCE_REPO $SOURCE_REPO true $BUILD_ID $BUILD_ATTEMPT"
  for ref in "$BACKEND" "$FRONTEND"; do
    got="$(docker image inspect --format '{{.Os}}/{{.Architecture}} {{index .Config.Labels "org.opencontainers.image.revision"}} {{index .Config.Labels "org.opencontainers.image.source"}} {{index .Config.Labels "io.nammatn.source-repo"}} {{index .Config.Labels "io.nammatn.release"}} {{index .Config.Labels "io.nammatn.build-id"}} {{index .Config.Labels "io.nammatn.build-attempt"}}' "$ref")"
    [ "$got" = "$want" ] || die "$ref is '$got', expected '$want'"
  done
}

case "${1:-}" in
  build)
    cd "$(git rev-parse --show-toplevel)"
    [ "$(git rev-parse HEAD)" = "$RELEASE_SHA" ] || die "checkout is not $RELEASE_SHA"
    [ -z "$(git status --porcelain)" ] || die "checkout is not clean"
    build_image "$BACKEND" backend
    build_image "$FRONTEND" -f Dockerfile.frontend .
    check_images
    docker save -o "$IMAGE_ARCHIVE" "$BACKEND" "$FRONTEND"
    ;;
  publish)
    : "${GHCR_USER:?GHCR_USER is required}" "${GHCR_TOKEN:?GHCR_TOKEN is required}"
    docker load -i "$IMAGE_ARCHIVE"
    check_images
    DOCKER_CONFIG="$(mktemp -d)"
    export DOCKER_CONFIG
    trap 'rm -rf -- "$DOCKER_CONFIG"' EXIT
    printf '%s' "$GHCR_TOKEN" | docker login "${REGISTRY%%/*}" -u "$GHCR_USER" --password-stdin
    unset GHCR_TOKEN
    docker push "$BACKEND"
    docker push "$FRONTEND"
    ;;
  *) die "usage: release-images.sh build|publish" ;;
esac
echo "release images: $1 done for $RELEASE_SHA"
