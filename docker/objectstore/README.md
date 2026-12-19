# NammaTN object store

This image is an unofficial, unmodified build of MinIO for Linux amd64 and
arm64. MinIO is licensed under AGPL-3.0. The image includes the upstream license
at `/licenses/MinIO-LICENSE`. The Dockerfile fetches and verifies the
[corresponding MinIO source at the pinned release](https://github.com/minio/minio/tree/RELEASE.2025-10-15T17-29-55Z).

Build and use the image from the repository root.

```sh
docker build -t nammatn-objectstore:local docker/objectstore
NAMMATN_MINIO_IMAGE=nammatn-objectstore:local docker compose up -d --build --wait
```

The server runs as UID and GID 10001. Make an existing data volume writable by
that user before switching images. See the [self-hosting guide](../../docs/self-hosting.md)
for storage settings.
