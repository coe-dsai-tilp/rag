FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /out/rag ./cmd/rag

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/rag /rag
EXPOSE 8095
ENTRYPOINT ["/rag"]
