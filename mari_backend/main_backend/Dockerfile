FROM golang:1.21

RUN mkdir -p /app/main_backend/

WORKDIR /app/main_backend

COPY . .
RUN go mod tidy
RUN go build main.go

CMD ["./main"]