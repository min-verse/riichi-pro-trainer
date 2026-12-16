# Build context is riichi-pro-trainer/ (see docker-compose.yml), because the
# image also carries the content in data/.
FROM golang:1.27-alpine AS build
WORKDIR /src/api
COPY api/go.mod ./
RUN go mod download
COPY api/ ./
# Go note: CGO off + static linking gives one self-contained binary, so the
# final image needs no Go toolchain, libc or shell.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
COPY data /data
ENV DATA_DIR=/data PORT=8080
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/server"]
