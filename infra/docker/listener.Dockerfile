# Listening app image: a static build served by nginx (docs/adr/0046).
# Build context: the repository root. The app uses the dashboard's copy of the
# design system, so that folder comes along, where the app looks for it.

FROM node:22.23.4-alpine AS build
WORKDIR /src/apps/listener
COPY apps/listener/package.json apps/listener/package-lock.json ./
RUN npm ci
COPY apps/dashboard/src/lib/ds /src/apps/dashboard/src/lib/ds
COPY apps/listener ./
# The API URL the browser calls; it is written into the build.
ARG PUBLIC_API_URL=http://localhost:8080
ENV PUBLIC_API_URL=$PUBLIC_API_URL
RUN npm run build

FROM nginx:1.30.6-alpine
COPY infra/docker/dashboard.nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/apps/listener/build /usr/share/nginx/html
