FROM node:22-alpine AS base

WORKDIR /frontend
COPY ./frontend/package.json ./frontend/package-lock.json ./
RUN npm ci

COPY ./frontend/ ./


# ---- Dev build ----
FROM base AS dev
EXPOSE 4200
CMD ["npx", "vite", "--host", "0.0.0.0", "--port", "4200"]


# ---- Prod build ----
FROM base AS preproduction
RUN npm run build


# ---- Prod packing ----
FROM nginx:1.27-alpine AS prod

COPY --from=preproduction /frontend/dist /dist
COPY ./docker/frontend/nginx.conf /etc/nginx/templates/default.conf.template

# the address of the backend container
ENV BACKEND_URL=http://backend:8800
EXPOSE 80
