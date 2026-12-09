# The api component: a static Go binary on distroless, as a non-root user,
# as the restricted Pod Security profile of preview namespaces requires.
FROM golang:1.27.4@sha256:6c84d962396dfb090cedb41e7ec9e9f979888641bb159a317a2bcb11c4f99bd5 AS builder
ARG PR_NUMBER=local
ARG COMMIT_SHA=local
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X main.pullRequest=${PR_NUMBER} -X main.commit=${COMMIT_SHA}" -o /api .

FROM gcr.io/distroless/static:nonroot@sha256:aafe993665bf6200db38a02c11a9351e782a84b6a45e7f33b6695638c88e3931
COPY --from=builder /api /api
USER 65532
ENTRYPOINT ["/api"]
