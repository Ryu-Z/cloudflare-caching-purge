FROM node:20-bookworm-slim AS builder
WORKDIR /app
COPY frontend/ .
RUN npm install
RUN npm run build

FROM nginx:stable-bookworm
RUN groupadd --system --gid 10001 app \
  && useradd --system --uid 10001 --gid app --create-home --home-dir /home/app --shell /usr/sbin/nologin app \
  && mkdir -p /tmp/nginx /var/cache/nginx /var/log/nginx /usr/share/nginx/html \
  && chown -R app:app /tmp/nginx /var/cache/nginx /var/log/nginx /usr/share/nginx/html
COPY frontend/nginx/nginx.conf /etc/nginx/nginx.conf
COPY frontend/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY --from=builder --chown=app:app /app/dist /usr/share/nginx/html
USER app
EXPOSE 8080
CMD ["nginx", "-g", "daemon off;"]
