# Build from the vmlc workspace root: docker build -f apps/website/Dockerfile .
FROM node:26-alpine AS build
WORKDIR /app
RUN corepack enable

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/website/package.json apps/website/package.json
RUN pnpm install --frozen-lockfile --filter vmlc-website...

COPY apps/website/index.html apps/website/vite.config.ts ./apps/website/
COPY apps/website/public ./apps/website/public
COPY apps/website/src ./apps/website/src

# This is public browser configuration, not a secret.
ARG VITE_WAITLIST_API_URL
ARG VITE_API_URL
ARG VITE_EMAIL
ARG VITE_PHONE
ARG VITE_VOLUNTEER_FORM_URL
ARG VITE_SHOW_VOLUNTEERS
ENV VITE_WAITLIST_API_URL=${VITE_WAITLIST_API_URL} \
    VITE_API_URL=${VITE_API_URL} \
    VITE_EMAIL=${VITE_EMAIL} \
    VITE_PHONE=${VITE_PHONE} \
    VITE_VOLUNTEER_FORM_URL=${VITE_VOLUNTEER_FORM_URL} \
    VITE_SHOW_VOLUNTEERS=${VITE_SHOW_VOLUNTEERS}
RUN pnpm --filter vmlc-website build

FROM nginx:alpine AS production
COPY apps/website/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/apps/website/dist /usr/share/nginx/html
EXPOSE 80
