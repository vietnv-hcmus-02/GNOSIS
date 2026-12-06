FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/gnosis ./cmd/server

FROM gcr.io/distroless/base-debian12:nonroot
COPY --from=build /out/gnosis /gnosis
EXPOSE 8080
ENTRYPOINT ["/gnosis"]
