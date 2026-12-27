# syntax=docker/dockerfile:1

# EventMatch Next.js web app. Build context: ./web

ARG NODE_VERSION=26-alpine

FROM node:${NODE_VERSION} AS deps
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci --no-audit --no-fund

FROM node:${NODE_VERSION} AS build
WORKDIR /app
ENV NEXT_TELEMETRY_DISABLED=1
COPY --from=deps /app/node_modules ./node_modules
COPY . .
# The /api/* rewrite to the Go API is resolved by `next build` and baked into the build,
# so the API URL is a build arg, not a runtime variable. The default matches the "api"
# service of docker-compose.yml.
ARG API_URL=http://api:8080
# public/ is optional: make sure it exists so the runtime stage can always copy it.
RUN mkdir -p public && NEXT_OUTPUT=standalone npm run build

FROM node:${NODE_VERSION} AS runtime
WORKDIR /app
# Docker sets HOSTNAME to the container id: make the server listen on every interface instead.
ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    PORT=3000 \
    HOSTNAME=0.0.0.0
COPY --from=build --chown=node:node /app/public ./public
COPY --from=build --chown=node:node /app/.next/standalone ./
COPY --from=build --chown=node:node /app/.next/static ./.next/static
USER node
EXPOSE 3000
CMD ["node", "server.js"]
