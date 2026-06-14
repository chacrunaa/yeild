FROM golang:1.25-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./

RUN \
    --mount=type=cache,target=/go/pkg/mod,id=${MOUNT_CACHE_ID}-gomod \
    --mount=type=cache,id=${MOUNT_CACHE_ID}-go-build,target=/root/.cache/go-build \
    go env -w GOPROXY=https://nexus.syndicate-g.com/repository/go-proxy-group/,https://athens.syndicate-g.com,direct && \
    go mod download


COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /runtime ./cmd/runtime/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /initializer ./cmd/initializer/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /template ./cmd/jobs/template/main.go

FROM alpine:3
RUN apk --no-cache add tzdata ca-certificates
WORKDIR /root/
COPY --from=builder /runtime /bin/runtime
COPY --from=builder /initializer /bin/initializer
COPY --from=builder /template /bin/template
COPY migrations migrations
EXPOSE 8080
ENTRYPOINT ["/bin/runtime"]
