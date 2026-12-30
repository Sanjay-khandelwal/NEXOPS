# Docker Agent

This standalone service provides `GET /api/v1/containers` by connecting to a
Linux host's Docker Engine through its Unix socket. It listens on port `8085`.
The endpoint lists running containers by default; add `?all=true` to include
stopped containers. `GET /health` checks Docker reachability.

## Deploy with Docker Compose

Requirements: Docker Engine, Docker Compose, and a Linux host with access to
the Docker socket. From this directory, set the socket path and its group ID,
then build and start the service:

```sh
export DOCKER_SOCKET_PATH=/var/run/docker.sock
export DOCKER_GID="$(stat -c '%g' "$DOCKER_SOCKET_PATH")"
docker compose up --build -d
```

The service runs as UID `10001` with the socket's group added as a supplementary
group. Compose publishes the API only on host loopback:

```sh
curl http://127.0.0.1:8085/health
curl http://127.0.0.1:8085/api/v1/containers
curl 'http://127.0.0.1:8085/api/v1/containers?all=true'
```

To stop it:

```sh
docker compose down
```

## Code layout

- `cmd/docker-agent`: process entrypoint
- `internal/bootstrap`: dependency wiring and graceful HTTP shutdown
- `internal/config`: environment-backed listener configuration
- `internal/transport/http`: routes and HTTP handlers
- `internal/application`: container discovery use case
- `internal/domain`: container model
- `internal/infrastructure/docker`: Docker Engine client and adapter

Set `DOCKER_SOCKET_PATH` to use a socket at a different host path. The default
in-container endpoint is `unix:///var/run/docker.sock`; override it with
`DOCKER_HOST` only if you intend to use another Docker endpoint. To publish on
a different host interface or port, edit the `ports` entry in `compose.yaml`;
keep it loopback-bound unless protected by an authenticated network gateway.

## Security

Access to the Docker socket is highly privileged. A process that can control
the Docker daemon can generally start privileged containers, access host
filesystems, and effectively gain root-level control of the host. The
non-root UID and read-only container filesystem do not reduce the authority
granted by this socket. Deploy only an image you trust, restrict access to
this service, and avoid exposing the socket or API to untrusted users.

## Build an image

```sh
docker build -t docker-agent:local .
```
