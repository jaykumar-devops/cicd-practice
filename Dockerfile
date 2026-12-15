FROM golang:1.23-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -o app .

FROM alpine:3.18
RUN apk upgrade --no-cache
WORKDIR /app
COPY --from=build /app/app .
CMD ["./app"]
