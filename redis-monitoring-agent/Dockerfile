FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder

ARG GOPATH="/home/netcrk/go"
ENV GOPATH=${GOPATH}

WORKDIR /src

COPY source/go.mod source/go.sum ./
RUN go mod download

COPY source ./
RUN mkdir -p bin \
  && go build \
       -o ./bin/monitoring-watcher \
       -gcflags "all=-trimpath=${GOPATH}" \
       -asmflags "all=-trimpath=${GOPATH}"

FROM redis:8.10.5-alpine@sha256:2a58d42216369bf49c5054fd0c6dd01586c1805f84af3ec93a3bcb88f8d119cd AS redis
FROM telegraf:1.41.0-alpine@sha256:f25ea28084d19bf15374caa21efbe165c2a14f0916ccc09a61fc7a1889311c25

USER root
COPY health.sh /health.sh
COPY get_metrics.sh /opt/telegraf/scripts/
RUN chown 1001:1001 /opt/telegraf/scripts/get_metrics.sh

#timeout tool has issues with alpine 10+
#fix for "timeout: unrecognized option: t"
RUN apk update \
    && apk add --no-cache coreutils tini gcompat \
    && apk upgrade --no-cache

COPY --from=redis /usr/local/bin/redis-server /usr/bin/redis-server
COPY --from=redis /usr/local/bin/redis-cli /usr/bin/redis-cli

# Fixed "not found" issue
# ldd /bin/...
#RUN ln -s /lib/libc.musl-x86_64.so.1 /lib64/ld-linux-x86-64.so.2

COPY --from=builder /src/bin/monitoring-watcher /bin/monitoring-watcher
USER 1001
ENTRYPOINT ["/bin/monitoring-watcher"]

#ENTRYPOINT ["/sbin/tini", "--"]
#CMD ["telegraf"]
