# syntax=docker/dockerfile:1.27.1
FROM golang:1.22 as build

WORKDIR /app

COPY . .

RUN go mod download && \
    make build

FROM gcr.io/distroless/static-debian11

ADD --checksum=sha256:90a6f1a7978a1b1b096dca6c57511ca48d3b8cf052f8e704baf358f34ea2f21b --chmod=0444 https://truststore.pki.rds.amazonaws.com/global/global-bundle.pem /etc/ssl/certs/rds-global-bundle.pem

COPY --from=build /app/bin/api /

CMD ["/api"]
