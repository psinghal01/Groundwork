# Build stage (context must be repo root)
FROM oven/bun:1.2.13-alpine AS builder

WORKDIR /app

COPY package.json bun.lock turbo.json ./
COPY packages/zod/package.json ./packages/zod/package.json
COPY packages/openapi/package.json ./packages/openapi/package.json
COPY packages/emails/package.json ./packages/emails/package.json
COPY apps/frontend/package.json ./apps/frontend/package.json

RUN bun install --frozen-lockfile

COPY packages/zod ./packages/zod
COPY packages/openapi ./packages/openapi
COPY apps/frontend ./apps/frontend

ARG VITE_API_URL=http://localhost:8080
ARG VITE_CLERK_PUBLISHABLE_KEY=""
ARG VITE_ENV=local

ENV VITE_API_URL=${VITE_API_URL}
ENV VITE_CLERK_PUBLISHABLE_KEY=${VITE_CLERK_PUBLISHABLE_KEY}
ENV VITE_ENV=${VITE_ENV}

RUN bun run --cwd packages/zod build \
    && bun run --cwd packages/openapi build \
    && bun run --cwd apps/frontend build

# Runtime stage
FROM nginx:1.27-alpine

COPY apps/frontend/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/apps/frontend/dist /usr/share/nginx/html

EXPOSE 80

HEALTHCHECK --interval=15s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1/ > /dev/null 2>&1 || exit 1

CMD ["nginx", "-g", "daemon off;"]
