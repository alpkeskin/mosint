FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /mosint ./cmd/mosint

FROM gcr.io/distroless/static:nonroot
COPY --from=build /mosint /mosint
EXPOSE 8080
ENTRYPOINT ["/mosint"]
CMD ["serve", "--addr", ":8080"]
