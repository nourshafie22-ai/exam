# Install guide: status-pinger

Needs Go 1.23. From the app folder:

1. `go mod download`: download the dependencies listed in go.mod
2. `CGO_ENABLED=0 go build -o pinger .`: compile main.go into one static program called pinger (CGO_ENABLED=0: it needs no system libraries)
3. `./pinger`: start it on port 8081

- Only go.mod and main.go are needed to build. Nothing else is needed to run.

## For the Dockerfiles

| File | Stage | Base image |
| --- | --- | --- |
| Dockerfile.single | the only stage | `golang:1.23` |
| Dockerfile.multi | build stage | `golang:1.23-alpine` |
| Dockerfile.multi | final stage | `gcr.io/distroless/static-debian12:nonroot` |

Multi-stage hint: Compile in the build stage and copy only the pinger program into the final stage. distroless has no shell, so the final stage cannot use RUN, and CMD/ENTRYPOINT must be exec form.
