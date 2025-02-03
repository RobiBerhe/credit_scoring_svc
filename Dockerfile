FROM golang:1.23.2 AS builder

WORKDIR /app

# cache dependecies
# COPY go.mod ./
COPY go.mod go.sum ./

RUN go mod download

# copy source files and build

COPY . .
COPY .env .



# RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -x -v -o main .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -x -v -o main ./cmd/api/main.go

FROM alpine:latest

WORKDIR /root
COPY --from=builder /app/main .

# added


COPY --from=builder /app/.env .
EXPOSE 5565


CMD [ "./main" ]