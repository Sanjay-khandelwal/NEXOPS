FROM golang:1.26.3 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY . .
RUN CGO_ENABLED=0 go build -o /identity-organization-service ./cmd/api

FROM scratch
COPY --from=build /identity-organization-service /identity-organization-service
COPY --from=build /src/migrations /migrations
ENTRYPOINT ["/identity-organization-service"]
