FROM node:22-bookworm-slim AS builder

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .

ARG VITE_API_URL=http://localhost:8081/api
ARG VITE_AI_ENGINE_URL=http://localhost:8000/api

ENV VITE_API_URL=${VITE_API_URL}
ENV VITE_AI_ENGINE_URL=${VITE_AI_ENGINE_URL}

RUN npm run build

FROM nginx:alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
