# syntax=docker/dockerfile:1

FROM node:24-alpine AS base
ENV NEXT_TELEMETRY_DISABLED=1
# Node 24 masih menyertakan corepack; fallback ke npm bila tidak tersedia.
RUN (corepack enable && corepack prepare pnpm@10.28.0 --activate) || npm install -g pnpm@10.28.0
WORKDIR /app

# ---- deps ----
FROM base AS deps
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN --mount=type=cache,id=pnpm,target=/root/.local/share/pnpm/store \
    pnpm install --frozen-lockfile

# ---- build ----
FROM base AS build
COPY --from=deps /app/node_modules ./node_modules
COPY . .
# Rewrites /api/v1 dievaluasi saat build → URL backend harus tersedia di sini.
ARG BACKEND_INTERNAL_URL=http://backend:8080
# NEXT_PUBLIC_* di-inline ke bundle saat build.
ARG NEXT_PUBLIC_APP_NAME=MathSMP
ARG NEXT_PUBLIC_CONTACT_URL
ENV BACKEND_INTERNAL_URL=${BACKEND_INTERNAL_URL} \
    NEXT_PUBLIC_APP_NAME=${NEXT_PUBLIC_APP_NAME} \
    NEXT_PUBLIC_CONTACT_URL=${NEXT_PUBLIC_CONTACT_URL}
RUN pnpm build

# ---- runtime (output standalone) ----
FROM node:24-alpine AS runner
WORKDIR /app
ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    PORT=3000 \
    HOSTNAME=0.0.0.0
COPY --from=build --chown=node:node /app/public ./public
COPY --from=build --chown=node:node /app/.next/standalone ./
COPY --from=build --chown=node:node /app/.next/static ./.next/static
USER node
EXPOSE 3000
HEALTHCHECK --interval=10s --timeout=5s --start-period=20s --retries=5 \
  CMD wget -q -O /dev/null http://127.0.0.1:3000/ || exit 1
CMD ["node", "server.js"]
