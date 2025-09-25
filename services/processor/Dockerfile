FROM golang:1.20-alpine
WORKDIR /app
COPY . .
RUN go build -o /processor ./cmd/processor
EXPOSE 8084
CMD ["/processor"]
