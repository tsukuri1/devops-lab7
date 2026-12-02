FROM --platform=$BUILDPLATFORM golang:1.22.12 AS builder
WORKDIR /src
COPY student-service/go.mod student-service/go.sum ./
RUN go mod download
COPY student-service/ ./
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd

FROM alpine:3.20
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /out/server ./server
USER 65532:65532
EXPOSE 8080 9090
ENTRYPOINT ["/app/server"]
