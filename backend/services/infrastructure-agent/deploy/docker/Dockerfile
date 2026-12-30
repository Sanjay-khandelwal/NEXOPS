FROM golang:1.26.3-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/manager ./cmd/agent

FROM alpine:3.22

RUN addgroup -S -g 10001 agent \
    && adduser -S -D -H -u 10001 -G agent agent

WORKDIR /app
COPY --from=build /out/manager /app/manager

USER 10001:10001
EXPOSE 8086
ENTRYPOINT ["/app/manager"]
