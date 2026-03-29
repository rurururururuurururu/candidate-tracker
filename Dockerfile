FROM golang:1.22-alpine
WORKDIR /app
COPY go.mod go.sum ./
COPY vendor/ ./vendor/
COPY . .
RUN go build -mod=vendor -o server .
EXPOSE 8080
CMD ["./server"]