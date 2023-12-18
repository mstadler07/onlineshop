FROM gitlab.lrz.de:5005/hm/dockerhub/golang:alpine as builder
WORKDIR /code
COPY . .
RUN go build -o /exec-orderService ./orderService/main.go

FROM alpine:latest
COPY --from=builder /exec-orderService /orderService
ENTRYPOINT [ "/orderService" ]