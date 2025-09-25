FROM golang:1.20-alpine
WORKDIR /app
COPY . .
RUN go build -o /simulator ./cmd/simulator
EXPOSE 0
CMD ["/simulator"]
