FROM golang:1.20-alpine
WORKDIR /app
COPY . .
RUN go build -o /ingestion ./cmd/ingestion
EXPOSE 8081
CMD ["/ingestion"]
