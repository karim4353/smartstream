FROM golang:1.20-alpine
WORKDIR /app
COPY . .
RUN go build -o /analytics ./cmd/analytics
EXPOSE 8085
CMD ["/analytics"]
