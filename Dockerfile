# The server alone: docker build -t atrilo . && docker run -p 8484:8484 -v atrilo:/data atrilo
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
ARG VERSION=dev
RUN cd server && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /atrilo .

FROM debian:trixie-slim
RUN apt-get update && apt-get install -y --no-install-recommends ffmpeg espeak-ng ca-certificates \
  && rm -rf /var/lib/apt/lists/* && useradd --system --uid 10001 atrilo && install -d -o atrilo /data
COPY --from=server /atrilo /usr/bin/atrilo
USER atrilo
ENV ATRILO_LISTEN=0.0.0.0:8484 ATRILO_DATA=/data
VOLUME /data
EXPOSE 8484
ENTRYPOINT ["/usr/bin/atrilo"]
