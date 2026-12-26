FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/ ./cmd/api ./cmd/worker ./cmd/migrate

FROM alpine:3.22
WORKDIR /app
RUN adduser -D app && mkdir -p /app/logs && chown app /app/logs
COPY --from=build /out/ ./
COPY migrations migrations
USER app
CMD ["/app/api"]
