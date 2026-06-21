FROM golang:1.22 AS build
WORKDIR /app
COPY . .
RUN go build -o estimator ./cmd/app

FROM debian:stable-slim
WORKDIR /app
COPY --from=build /app/estimator /app/estimator
COPY web /app/web
EXPOSE 8080
CMD ["/app/estimator"]
