ARG GO_BASE_IMAGE=golang:1.25.6
ARG BUILDPLATFORM=linux/amd64
ARG TARGETOS=linux
ARG TARGETARCH=amd64
FROM --platform=$BUILDPLATFORM ${GO_BASE_IMAGE} AS benzhi-build
ARG TARGETOS
ARG TARGETARCH
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}
ENV GOTOOLCHAIN=local
WORKDIR /src
COPY go.mod ./
RUN mkdir -p /go/pkg/mod && go mod download
COPY . .
RUN go build ./...
RUN mkdir -p /out && CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" go build -trimpath -o /out/benzhi-app ./cmd/seed-germination

FROM ${GO_BASE_IMAGE} AS benzhi-runtime
LABEL io.benzhi.delivery-template="backend-v2"
ENV GOTOOLCHAIN=local
WORKDIR /app
COPY --from=benzhi-build /go/pkg/mod /go/pkg/mod
COPY --from=benzhi-build /root/.cache/go-build /root/.cache/go-build
COPY --from=benzhi-build /src /app
COPY --from=benzhi-build /out/benzhi-app /usr/local/bin/benzhi-app
CMD ["/usr/local/bin/benzhi-app"]
