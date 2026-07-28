FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY *.go ./
RUN go build -o stwwtal-openmensa .

FROM alpine:3.19

RUN adduser -D -u 1000 app && mkdir -p /var/lib/stwwtal-openmensa && chown app:app /var/lib/stwwtal-openmensa
USER app

COPY --from=builder /app/stwwtal-openmensa /usr/local/bin/stwwtal-openmensa

EXPOSE 8080
VOLUME ["/var/lib/stwwtal-openmensa"]

ENTRYPOINT ["stwwtal-openmensa", "-listen", "0.0.0.0", "-cache-dir", "/var/lib/stwwtal-openmensa"]
