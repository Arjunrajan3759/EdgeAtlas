FROM --platform=$BUILDPLATFORM node:24-bookworm-slim@sha256:57701ab7c5e907b8a28c043c4ae5dad66156fc2016bc05602f07d688cf2c0202 AS tools
RUN npm install -g pnpm@10.34.10
WORKDIR /web
FROM tools AS source
COPY apps/web/package.json apps/web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile --strict-peer-dependencies
COPY apps/web/ .
FROM source AS check
RUN pnpm check && pnpm lint && pnpm test
FROM mcr.microsoft.com/playwright:v1.66.1-noble@sha256:6e51ecafc37cbc4a35e851b5610767561f89e7f0de7d2e91032b74a24f854199 AS browser
WORKDIR /web
COPY --from=source /web/ /web/
FROM source AS build
RUN --mount=type=secret,id=p4canary,env=PRIVATE_CANARY pnpm build && mkdir -p /state/data /state/config
FROM caddy:2-alpine@sha256:003a97808e781aa9f7e75cc2f43d34d461099031faf5e20faefb9f61126836f0
COPY infra/caddy/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /web/build /srv
ENV XDG_DATA_HOME=/state/data XDG_CONFIG_HOME=/state/config
COPY --from=build --chown=10001:10001 /state /state
USER 10001:10001
