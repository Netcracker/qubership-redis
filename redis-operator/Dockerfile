FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder
ARG GOPROXY=https://proxy.golang.org,direct
ENV CGO_ENABLED=0
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build \
      -o bin/dbaas-redis-operator \
      -trimpath \
      -ldflags "-s -w" \
      ./main.go

FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

ENV WORKDIR=/opt/operator/ \
    OPERATOR=/usr/local/bin/dbaas-redis-operator \
    USER_UID=1001 \
    USER_NAME=dbaas-redis-operator

WORKDIR ${WORKDIR}

COPY --from=builder /src/bin/dbaas-redis-operator ${OPERATOR}
COPY --from=builder /src/charts/helm/redis-operator/ deployments/charts/redis-operator/
COPY --from=builder /src/charts/helm/redis-operator/ helm-templates/redis-operator/

COPY build/bin /usr/local/bin

RUN apk update \
    && apk upgrade --no-cache \
    && apk add --no-cache curl \
    && rm -rf /var/cache/apk/*

RUN chmod +x /usr/local/bin/entrypoint \
    && chmod +x /usr/local/bin/user_setup \
    && /usr/local/bin/user_setup

ENTRYPOINT ["/usr/local/bin/entrypoint"]

USER ${USER_UID}
