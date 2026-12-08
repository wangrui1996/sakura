FROM golang:1.23 AS build

WORKDIR /src

COPY . .

RUN CGO_ENABLED=0 go build \
    -mod=vendor \
    -trimpath \
    -o /api \
    ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /api /api

ENTRYPOINT ["/api"]