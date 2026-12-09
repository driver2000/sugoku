FROM golang:1.27.5 AS build
# Fail instead of silently downloading a different toolchain.
ENV GOTOOLCHAIN=local
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Same flags as a local build: the Makefile is the single source of truth.
RUN make build

# `make docker-build` exports this stage's files into ./target.
FROM scratch AS export
COPY --from=build /src/target/sugoku /sugoku

FROM gcr.io/distroless/static:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /src/target/sugoku /sugoku
ENTRYPOINT ["/sugoku"]
