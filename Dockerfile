# syntax=docker/dockerfile:1
ARG BUILDPLATFORM=linux/amd64
FROM --platform=$BUILDPLATFORM golang:1.22 AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o /out/seed-germination ./cmd/seed-germination

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/seed-germination /seed-germination
EXPOSE 8080
ENTRYPOINT ["/seed-germination"]
