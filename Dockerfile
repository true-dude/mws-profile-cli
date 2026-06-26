# syntax=docker/dockerfile:1

FROM golang:1.22-bookworm AS build

WORKDIR /src

COPY go.mod ./
COPY *.go ./

ENV CGO_ENABLED=0

RUN go build -trimpath -ldflags="-s -w" -o /out/mws .

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /work

COPY --from=build /out/mws /usr/local/bin/mws

ENTRYPOINT ["/usr/local/bin/mws"]
CMD ["help"]
