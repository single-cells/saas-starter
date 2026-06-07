FROM golang:1.26.4-alpine

ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=$GOPROXY

RUN apk add --no-cache git ca-certificates tzdata \
    && go install github.com/air-verse/air@v1.65.3

WORKDIR /workspace/apps/api

COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download

CMD ["air", "-c", ".air.api.toml"]

