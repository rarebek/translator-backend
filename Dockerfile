FROM golang:1.24-alpine
WORKDIR /myapp

RUN apk add --no-cache gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN ./bin/swag init -g cmd/api/main.go -o ./docs --v3.1
RUN go get github.com/swaggo/swag/v2@latest

RUN go build -ldflags '-w -s' -a -o ./bin/api ./cmd/api \
    && go build -ldflags '-w -s' -a -o ./bin/migrate ./cmd/migrate

CMD ["/myapp/bin/api"]
EXPOSE 7888