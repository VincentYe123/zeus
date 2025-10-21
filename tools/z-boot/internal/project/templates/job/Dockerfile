#build stage
FROM harbor.westwell-research.com/hub/library/golang:1.25-bookworm as builder
WORKDIR /go/src/build
ENV GO111MODULE=on
ENV GOSUMDB=off
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# =====================
# 根据情况修改主程序包位置
# =====================
RUN for file in cmd/*/*.go; do fileName=${file##*/}; CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -v -o target/${fileName%.*} $file; done

#run stage
FROM harbor.qomolo.com/mirrors/distroless/static-debian12
WORKDIR /root
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories
RUN apk add --no-cache -U ca-certificates
RUN apk add --no-cache -U curl
RUN apk add --no-cache -U graphviz
COPY --from=builder /go/src/build/target/* ./
COPY --from=builder /go/src/build/config ./config