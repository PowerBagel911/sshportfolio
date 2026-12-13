# Build stage: compile a static binary (CGO off, so it needs no C libraries).
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /sshportfolio .

# Final stage: nothing but the binary. Assets are inside it via go:embed.
FROM scratch
COPY --from=build /sshportfolio /sshportfolio
# The host key is created at .ssh/id_ed25519 relative to here, i.e.
# /data/.ssh/id_ed25519, which compose.yaml mounts as a volume.
WORKDIR /data
ENTRYPOINT ["/sshportfolio"]
