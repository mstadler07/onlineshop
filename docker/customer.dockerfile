FROM gitlab.lrz.de:5005/hm/dockerhub/golang:alpine as builder
WORKDIR /code
COPY . .
RUN go build -o \exec-customerservice Code\blatt2-grp23\customerService\main.go

FROM alpine:latest
COPY --from=builder \exec-customerService \customerService
ENTRYPOINT [ "\customerService" ]