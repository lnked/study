FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /src
COPY go.mod main.go ads.go memory.go offline.go ./
RUN CGO_ENABLED=0 GOMAXPROCS=1 GOPROXY=off go build -tags memoryonly -p 1 -trimpath -o /ads .

FROM scratch
COPY --from=build /ads /ads
USER 65532:65532
ENTRYPOINT ["/ads", "--container"]
