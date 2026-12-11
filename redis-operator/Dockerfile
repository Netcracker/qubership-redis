FROM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS builder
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

FROM alpine:3.25.0@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc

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
