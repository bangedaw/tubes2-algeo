# syntax=docker/dockerfile:1
FROM golang:1.25 AS build
WORKDIR /app
COPY . .
RUN go build -o server ./cmd/server

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /app/server .
EXPOSE 8080
ENV BACKEND_HTTP_ADDR=:8080
ENTRYPOINT ["/app/server"]
