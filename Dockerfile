FROM git.mouse-lake.ts.net/containers/go:latest AS builder

WORKDIR /app
COPY . /app
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags '-extldflags "-static"' -trimpath -ldflags=-buildid= -o main .

FROM ghcr.io/greboid/dockerbase/nonroot:1.20261230.0

COPY --from=builder /app/main /identd
EXPOSE 8000
CMD ["/identd"]
