FROM golang:1.22-alpine AS build

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN go build -o /app/bin/api ./cmd/api \
    && go build -o /app/bin/seed ./cmd/seed

FROM alpine:3.20

WORKDIR /app
RUN adduser -D -g '' appuser
COPY --from=build /app/bin/api /app/api
COPY --from=build /app/bin/seed /app/seed
USER appuser

EXPOSE 8080
CMD ["/app/api"]
