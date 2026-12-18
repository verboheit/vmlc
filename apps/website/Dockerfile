# syntax=docker/dockerfile:1
# Build from the vmlc workspace root: docker build -f apps/website/Dockerfile .
#
# PostHog source map upload is opt-in. To upload, pass the project ID and the key:
#   HOG_PERSONAL_API_KEY=<key> docker build -f apps/website/Dockerfile \
#     --build-arg POSTHOG_PROJECT_ID=396636 \
#     --secret id=HOG_PERSONAL_API_KEY,env=HOG_PERSONAL_API_KEY .
# Without the key the upload is skipped. The release version defaults to the
# manifest version; pass --build-arg POSTHOG_RELEASE_VERSION=<git sha or tag> to override.
FROM node:26-alpine AS build
WORKDIR /app
RUN npm install --global corepack && corepack enable

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/website/package.json apps/website/package.json
RUN pnpm install --frozen-lockfile --filter vmlc-website...

COPY apps/website/vite.config.ts apps/website/react-router.config.ts apps/website/posthog.json ./apps/website/
COPY apps/website/public ./apps/website/public
COPY apps/website/src ./apps/website/src

# This is public browser configuration, not a secret.
ARG VITE_API_URL
ARG VITE_EMAIL
ARG VITE_PHONE
ARG VITE_VOLUNTEER_FORM_URL
ARG VITE_SHOW_VOLUNTEERS
ARG VITE_PUBLIC_POSTHOG_PROJECT_TOKEN
ARG VITE_PUBLIC_POSTHOG_HOST
ENV VITE_API_URL=${VITE_API_URL} \
    VITE_EMAIL=${VITE_EMAIL} \
    VITE_PHONE=${VITE_PHONE} \
    VITE_VOLUNTEER_FORM_URL=${VITE_VOLUNTEER_FORM_URL} \
    VITE_SHOW_VOLUNTEERS=${VITE_SHOW_VOLUNTEERS} \
    VITE_PUBLIC_POSTHOG_PROJECT_TOKEN=${VITE_PUBLIC_POSTHOG_PROJECT_TOKEN} \
    VITE_PUBLIC_POSTHOG_HOST=${VITE_PUBLIC_POSTHOG_HOST}

# Source map upload settings. These are not secrets; the API key is mounted below.
# The build has no .git and no CI variables, so the release version is supplied here.
ARG POSTHOG_PROJECT_ID
ARG POSTHOG_RELEASE_VERSION
ENV POSTHOG_PROJECT_ID=${POSTHOG_PROJECT_ID} \
    POSTHOG_RELEASE_VERSION=${POSTHOG_RELEASE_VERSION}
# The key is a BuildKit secret visible to this command only, never an ARG or ENV.
# Without it the project ID is dropped, so the upload is skipped instead of failing.
RUN --mount=type=secret,id=HOG_PERSONAL_API_KEY,env=HOG_PERSONAL_API_KEY,required=false \
    if [ -z "$HOG_PERSONAL_API_KEY" ]; then unset POSTHOG_PROJECT_ID; fi; \
    export POSTHOG_RELEASE_VERSION="${POSTHOG_RELEASE_VERSION:-$(node -p "require('./apps/website/package.json').version")}"; \
    pnpm --filter vmlc-website build

FROM nginx:alpine AS production
COPY apps/website/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/apps/website/build/client /usr/share/nginx/html
EXPOSE 80
