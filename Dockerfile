FROM golang:latest AS builder

ENV PORT=5829

WORKDIR /build

COPY go.mod ./

RUN go mod download

COPY . .

RUN go build -o /app ./src

FROM alpine:3.21 as final

COPY --from=builder /app /bin/app

EXPOSE 5829

CMD ["bin/app"]
