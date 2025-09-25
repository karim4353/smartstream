FROM golang:1.20-alpine
WORKDIR /app
COPY . .
RUN go build -o /worker ./cmd/worker
EXPOSE 8086
CMD ["/worker"]
