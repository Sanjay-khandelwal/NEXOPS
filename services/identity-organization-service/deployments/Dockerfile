FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY . .
RUN CGO_ENABLED=0 go build -o /identity-organization-service ./cmd/api

FROM scratch
COPY --from=build /identity-organization-service /identity-organization-service
ENTRYPOINT ["/identity-organization-service"]
