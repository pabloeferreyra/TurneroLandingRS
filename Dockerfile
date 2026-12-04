FROM golang:1.25.5-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY assets.go ./
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
COPY static ./static
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o /turnero ./cmd/web

FROM scratch
COPY --from=build /turnero /turnero
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/turnero"]
