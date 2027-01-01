FROM golang:1.26.3 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o gomarket ./cmd/api

FROM alpine:3.23

WORKDIR /app

COPY --from=build /app/gomarket .

EXPOSE 5050

ENTRYPOINT ["./gomarket"]