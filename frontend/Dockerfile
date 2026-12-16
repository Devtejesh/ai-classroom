FROM node:22-bookworm-slim AS builder

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .

ARG VITE_API_URL=http://localhost:8081/api
ARG VITE_AI_ENGINE_URL=http://localhost:8000/api
ARG VITE_BANKING_ARENA_ENABLED=false

ENV VITE_API_URL=${VITE_API_URL}
ENV VITE_AI_ENGINE_URL=${VITE_AI_ENGINE_URL}
ENV VITE_BANKING_ARENA_ENABLED=${VITE_BANKING_ARENA_ENABLED}

RUN npm run build

FROM nginx:alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
    CMD wget -q --spider http://127.0.0.1/ || exit 1

CMD ["nginx", "-g", "daemon off;"]
