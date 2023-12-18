FROM gitlab.lrz.de:5005/hm/dockerhub/golang:alpine as builder
WORKDIR /code
COPY . .
RUN go build -o /exec-stockService ./stockService/main.go

FROM alpine:latest
COPY --from=builder /exec-stockService /stockService
ENTRYPOINT [ "/stockService" ]