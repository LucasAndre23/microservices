# Build stage
FROM golang:1.25 as builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/payment ./cmd

# Final image
FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/payment /bin/payment
EXPOSE 50051
ENTRYPOINT ["/bin/payment"]
