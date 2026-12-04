FROM golang:1.22-alpine AS build
WORKDIR /app
COPY main.go .
RUN go mod init risk-api && go build -o risk-api main.go

FROM alpine:latest
WORKDIR /app
COPY --from=build /app/risk-api .
EXPOSE 7000
CMD ["./risk-api"]
