FROM golang:1.26.3-alpine AS build

ARG AGENT_VERSION=dev

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${AGENT_VERSION}" -o /out/docker-agent ./cmd/docker-agent

FROM alpine:3.22

RUN addgroup -S -g 10001 agent \
    && adduser -S -D -H -u 10001 -G agent agent \
    && mkdir -p /var/lib/docker-agent \
    && chown 10001:10001 /var/lib/docker-agent

WORKDIR /app
COPY --from=build /out/docker-agent /app/docker-agent

USER 10001:10001
EXPOSE 8085
ENTRYPOINT ["/app/docker-agent"]
