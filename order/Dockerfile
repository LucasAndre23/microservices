# Build stage
FROM golang:1.25 as builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/order ./cmd

# Final image
FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/order /bin/order
EXPOSE 50052
ENTRYPOINT ["/bin/order"]
