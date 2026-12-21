FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS source
WORKDIR /src
COPY apps/server/go.* ./
RUN go mod download && go mod verify
COPY apps/server/ .
FROM source AS check
RUN --mount=type=cache,target=/root/.cache/go-build test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./...
FROM source AS plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12 && go install connectrpc.com/connect/cmd/protoc-gen-connect-go@v1.21.1 && protoc-gen-go --version && protoc-gen-connect-go --version
FROM source AS build
ARG TARGETARCH
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -trimpath -o /out/ ./cmd/...
FROM scratch
COPY --from=build /out/ /
USER 65532:65532
ENTRYPOINT ["/api"]
