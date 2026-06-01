FROM golang:1.22-alpine AS build

WORKDIR /src/apps/api

COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download

COPY apps/api ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

FROM alpine:3.20

WORKDIR /app
COPY --from=build /bin/api /app/api

EXPOSE 8080
CMD ["/app/api"]
