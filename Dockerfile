#FROM public.ecr.aws/c7u5t5f2/golang-alpine:latest AS builder
FROM golang:alpine AS builder

LABEL stage=gobuilder

#ENV CGO_ENABLED 0

# RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

RUN apk update --no-cache && apk add --no-cache tzdata git
# ADD .netrc /root/.netrc
# RUN chmod 600 /root/.netrc


WORKDIR /build

COPY . .
RUN go get git.168tzi.com/cash/common@d1c95f5604a42e46a5ec4528c676eec3b83287c1
RUN go mod tidy
COPY ./etc /app/etc
RUN go build -ldflags="-s -w" -o /app/tgbot ./tgbot.go

FROM public.ecr.aws/c7u5t5f2/alpine:latest

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
ENV TZ=UTC

WORKDIR /app
COPY --from=builder /app/tgbot /app/tgbot
COPY --from=builder /app/etc /app/etc

CMD ["./tgbot", "-f", "etc/tgbot.yaml"]