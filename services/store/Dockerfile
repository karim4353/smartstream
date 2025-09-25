FROM golang:1.20-alpine
WORKDIR /app
COPY . .
RUN go build -o /store ./cmd/store
EXPOSE 8082
CMD ["/store"]
