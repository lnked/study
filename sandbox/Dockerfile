FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS builder
ENV CGO_ENABLED=0 GOMAXPROCS=1 GOCACHE=/cache GOENV=off GOTOOLCHAIN=local
COPY main.go /src/main.go
RUN go build -p 1 -o /supervisor /src/main.go && \
    go build -p 1 fmt bufio errors strings strconv math time sort slices math/rand encoding/json net/http net/http/httptest context io && \
    chmod -R a+rX /cache

FROM scratch
COPY --from=builder /usr/local/go /usr/local/go
COPY --from=builder /cache /cache
COPY --from=builder /supervisor /supervisor
ENV PATH=/usr/local/go/bin GOMAXPROCS=1
WORKDIR /work
USER 65532:65532
ENTRYPOINT ["/supervisor"]
