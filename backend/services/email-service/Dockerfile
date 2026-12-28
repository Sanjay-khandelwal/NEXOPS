FROM golang:1.26.8 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY . .
RUN CGO_ENABLED=0 go build -o /email-service ./cmd/api

FROM scratch
COPY --from=build /email-service /email-service
ENTRYPOINT ["/email-service"]
