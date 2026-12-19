# Self-hosting NammaTN

Use Docker with the Compose plugin for PostgreSQL/PostGIS, object storage and the Go API. The [quick start](../README.md#quick-start) also runs the Angular frontend locally.

## Configure an instance

Copy [.env.example](../.env.example) to `.env`. Set a unique `ADMIN_EMAIL`, a strong `ADMIN_PASSWORD`, strong database and object storage credentials, and a random `JWT_SECRET`. Keep the environment file and backups accessible only to operators. Use your own OAuth clients and storage configuration.

For a local instance, start the default Compose stack and verify the API.

```sh
docker compose up -d --build --wait
curl --fail http://localhost:8080/healthz
```

To populate reference data, run `docker compose --profile seed run --rm seed`. To start the frontend, run `npm ci` and `npm start`, then open <http://localhost:4200>.

## Configure object storage

The default object-store image is an unofficial, unmodified AGPL-3.0 build of
MinIO. See the [image build instructions](../docker/objectstore/README.md),
[upstream source for this release](https://github.com/minio/minio/tree/RELEASE.2025-10-15T17-29-55Z)
and [license](https://github.com/minio/minio/blob/RELEASE.2025-10-15T17-29-55Z/LICENSE).
The upstream repository is archived. Replacing MinIO is tracked as a follow-up
in the self-hosting roadmap below.

To build from source locally, run `docker build -t nammatn-objectstore:local docker/objectstore`
and set `NAMMATN_MINIO_IMAGE=nammatn-objectstore:local` in `.env`. The same override
accepts another compatible MinIO image reference or digest. The image runs as
UID/GID 10001. When reusing a volume, back it up and make it writable by that user
before starting the container.

Change the default `minioadmin` credentials by setting both `MINIO_ROOT_USER` and
`MINIO_ROOT_PASSWORD`. Keep the console (container port 9001) private. For the
base Compose file, set `MINIO_CONSOLE_PORT=127.0.0.1:9003` for loopback access.
The HTTPS example below publishes only the API port.

The base Compose file enables bucket provisioning at startup. The backend
creates the media buckets and installs an anonymous object-read policy on the
upload bucket when it has no policy. The private bucket requires authentication.
Set `STORAGE_PROVISION_BUCKETS=false` if you manage storage yourself. The backend
defaults to disabled outside Compose, and the production overlay assumes
pre-provisioned buckets.

With provisioning enabled, a different existing upload bucket policy stops
startup. Set `STORAGE_PROVISION_REPLACE_POLICY=true` only if you intend to replace
that policy with anonymous object reads.

You can use any S3-compatible store that supports path-style requests and
presigned PUT and GET requests. Set `STORAGE_ENDPOINT` to the backend-facing S3
endpoint, `STORAGE_EXTERNAL_ENDPOINT` to the browser-facing endpoint, and set
`STORAGE_BUCKET`, `STORAGE_REGION`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY` and
`STORAGE_PUBLIC_BASE` for that store. For pre-provisioned storage, grant anonymous
`s3:GetObject` on the upload bucket, create a private `<upload-bucket>-private`
bucket, and allow browser uploads from your frontend origin in the store's CORS
settings. If you use the production overlay with an external store, set these
variables in a final Compose overlay and remove the backend dependency on the
bundled MinIO service.

## Serve an instance over HTTPS

Use the [production Compose overlay](../docker-compose.prod.yml) to configure the frontend and production services. Build both images from the same source revision. Set `GOOGLE_CLIENT_ID` to your own web OAuth client ID and `CARTO_BASEMAP_API_KEY` to your own basemap key in `.env`. Review the overlay's port bindings and volume settings for your environment before starting it.

Set `APP_ENV=production`, restrict `CORS_ORIGINS` to your HTTPS frontend origin, and keep `COOKIE_SECURE=true`. Production requires a `WITHHELD_PHONE_KEY` that matches the startup canary. For an independent instance, generate an installation-specific 32-byte key with `openssl rand -hex 32` and store it in `.env`. The canary is the lowercase hex HMAC-SHA-256 of the ASCII string `0000000000` using the 32 decoded key bytes. Configure that canary and the keyed digests for your instance’s withholding list in the [withholding implementation](../backend/internal/livecontacts/withheld.go) before building the backend image. Configure `STORAGE_EXTERNAL_ENDPOINT` and `STORAGE_PUBLIC_BASE` for your HTTPS media endpoint and set `MINIO_CORS_ORIGIN` to your frontend origin. The following example uses a local reverse proxy and leaves the tunnel service stopped. It requires Docker Compose 2.24.4 or newer for the port overrides.

```sh
docker build -t nammatn-backend:local ./backend
docker build -f Dockerfile.frontend -t nammatn-frontend:local .
```

Save the following as `compose.local.yml` and configure your TLS reverse proxy to forward app traffic to loopback port 8088 and media traffic to loopback port 9002. This example enables bucket provisioning for a fresh instance.

```yaml
services:
  db:
    ports: !reset []
  minio:
    ports: !override ["127.0.0.1:9002:9000"]
  backend:
    image: nammatn-backend:local
    environment:
      STORAGE_PROVISION_BUCKETS: "true"
    ports: !reset []
  frontend:
    image: nammatn-frontend:local
    ports: ["127.0.0.1:8088:80"]
```

```sh
docker compose -f docker-compose.yml -f docker-compose.prod.yml -f compose.local.yml config --quiet
docker compose -f docker-compose.yml -f docker-compose.prod.yml -f compose.local.yml up -d --wait backend frontend
```

Back up the database and uploaded objects before upgrades. Test that you can restore both to an isolated instance. See [SECURITY.md](../SECURITY.md) for operator guidance and [DATA.md](../DATA.md) for data provenance.

## Self-hosting roadmap

- [ ] Evaluate a maintained S3-compatible replacement for the archived MinIO server and test migration of both media buckets.
