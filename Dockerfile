# The server alone. See compose.yaml.
# The first start prints a setup code in the log.
FROM node:24-trixie-slim AS screens
WORKDIR /src
COPY web/ web/
RUN mkdir -p server/internal/web && cd web && npm install --global --silent pnpm@10.28.0 \
  && pnpm install --frozen-lockfile && pnpm build

FROM golang:1.27-trixie AS server
WORKDIR /src
COPY server/ server/
COPY --from=screens /src/server/internal/web/dist server/internal/web/dist
COPY REPOSITORY VERSION ./
ARG VERSION
RUN cd server && CGO_ENABLED=0 go build -trimpath -o /atrilo \
  -ldflags "-s -w -X main.version=${VERSION:-$(cat ../VERSION)} -X main.repository=$(cat ../REPOSITORY)" .

FROM debian:trixie-slim
RUN apt-get update && apt-get install -y --no-install-recommends ffmpeg espeak-ng ca-certificates \
  && rm -rf /var/lib/apt/lists/* && useradd --system --uid 10001 atrilo && install -d -o atrilo /data
COPY --from=server /atrilo /usr/bin/atrilo
USER atrilo
ENV ATRILO_DATA=/data ATRILO_INSTALL=docker
VOLUME /data
EXPOSE 8484
ENTRYPOINT ["/usr/bin/atrilo"]
