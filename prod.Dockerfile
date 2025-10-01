# Build environment
# -----------------
FROM golang:1.24-alpine as build-env
WORKDIR /myapp

RUN apk add --no-cache gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN ./bin/swag init -g cmd/api/main.go -o ./docs --v3.1
RUN go get github.com/swaggo/swag/v2@latest

RUN go build -ldflags '-w -s' -a -o ./bin/api ./cmd/api \
    && go build -ldflags '-w -s' -a -o ./bin/migrate ./cmd/migrate


# Deployment environment
# ----------------------
FROM alpine

COPY --from=build-env /myapp/bin/api /myapp/
COPY --from=build-env /myapp/bin/migrate /myapp/
COPY --from=build-env /myapp/migrations /myapp/migrations
COPY --from=build-env /myapp/docs /myapp/docs

EXPOSE 8080
CMD ["/myapp/api"]