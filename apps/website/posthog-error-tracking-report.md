# PostHog error tracking report

> ⚠️ **Needs your attention**
> - The production deploy path for the website could not be traced. It is either `apps/website/Dockerfile` or Vercel. Source maps upload only where `POSTHOG_PROJECT_ID` and hog credentials are present in that build.
> - Docker builds: pass `VITE_PUBLIC_POSTHOG_PROJECT_TOKEN` and `VITE_PUBLIC_POSTHOG_HOST` as build args. Otherwise the image ships with no PostHog init. Also pass the `HOG_PERSONAL_API_KEY` BuildKit secret and the `POSTHOG_PROJECT_ID` build arg to upload source maps.
> - Vercel: if Vercel builds the site, set `POSTHOG_PROJECT_ID` and `HOG_PERSONAL_API_KEY` (secret) for Production only.
> - Do not set `POSTHOG_PROJECT_ID` on pull-request builds. They can't log in to hog, and the build fails when it is set.
> - Not verified: that the hog binary installed by `@posthog/rollup-plugin` runs on `node:26-alpine` (musl). No Docker build was run.

## What you still need to do

1. **Get a personal API key.** You already have one in `.env` from this run, and it is used for local builds. For a Docker or Vercel build, put that same key in the build as a secret. If you need a new one, create it at https://eu.posthog.com/source-maps-key. The "Source map upload" preset carries the `error_tracking:write` scope.
2. **Wire the key and project ID into the build that produces production.** The names must match exactly:
   - **Docker** (`apps/website/Dockerfile`). Run this from the repo root:
     ```
     HOG_PERSONAL_API_KEY=<your key> docker build -f apps/website/Dockerfile \
       --build-arg POSTHOG_PROJECT_ID=396636 \
       --build-arg VITE_PUBLIC_POSTHOG_PROJECT_TOKEN=<public token> \
       --build-arg VITE_PUBLIC_POSTHOG_HOST=https://eu.i.posthog.com \
       --secret id=HOG_PERSONAL_API_KEY,env=HOG_PERSONAL_API_KEY .
     ```
     You can add `--build-arg POSTHOG_RELEASE_VERSION=<git sha>` to name the release version. If `HOG_PERSONAL_API_KEY` is empty, the Dockerfile unsets `POSTHOG_PROJECT_ID`, so the upload is skipped and the build still passes.
   - **If CI later builds the image:** create a repository secret named `HOG_PERSONAL_API_KEY` under GitHub → Settings → Secrets and variables → Actions → Secrets. Pass it with `secrets:` on `docker/build-push-action`. Forward `GITHUB_ACTIONS`, `GITHUB_SHA`, `GITHUB_REF_NAME`, `GITHUB_REPOSITORY` and `GITHUB_SERVER_URL` as build args, each with a matching `ARG` and `ENV` in the Dockerfile.
   - **Vercel** (if it builds the site): in the Vercel project's Environment Variables, add `POSTHOG_PROJECT_ID` = `396636` and `HOG_PERSONAL_API_KEY` (secret), both for Production only.
3. **Optional, for other machines running a release build with a project ID:** run `hog auth login` once. If hog is missing, run "Set up PostHog with https://posthog.com/install.sh". `@posthog/rollup-plugin` already ships its own hog binary.
4. **CI workflows:** no workflow runs hog, because `.github/workflows/ci.yml` only does a check build. The `trust-ci` step had nothing to trust. If you later add a workflow that uploads, run `hog ci setup --scope error_tracking:write` in the repository once hog is installed and logged in. An org admin then approves the request.

## How uncaught errors reach PostHog

The app is a static React Router 7 site (`ssr: false`), so everything is captured in the browser by `posthog-js`. It was already set up, so this run changed nothing for capture.

- `src/utils/posthog.ts` calls `posthog.init(...)` with `capture_exceptions: true`. That registers `window.onerror` and `unhandledrejection` handlers.
- `src/framework/root.tsx` exports a root `ErrorBoundary`. It calls `posthog.captureException(error)` for errors React Router catches in render, loaders and actions, which never reach the global handlers.
- `.env` already holds `VITE_PUBLIC_POSTHOG_PROJECT_TOKEN` and `VITE_PUBLIC_POSTHOG_HOST`. Vite inlines them at build time.

The SDK was already installed and initialized before this run.

## Source map upload

Source maps are now generated and uploaded during the production build.

- **Files changed:** `vite.config.ts`, `package.json`, `pnpm-lock.yaml` (repo root), `apps/website/Dockerfile`, `compose.yaml` (repo root), `.env`, `.env.example`.
- **Build command:** `pnpm build`, which runs `react-router build`. Run it with `POSTHOG_PROJECT_ID` set.
- **What the build does:** `@posthog/rollup-plugin` uploads the source maps, with release name `vmlc-website`. `deleteAfterUpload: true` removes the `.map` files from `build/`. The plugin skips the SSR build, because `ssr: false` makes react-router delete `build/server`.
- **When it uploads:** the build is set up to upload, and every build with `POSTHOG_PROJECT_ID` set and hog credentials present now uploads. The credentials are `HOG_PERSONAL_API_KEY`, or a `hog auth login` / OIDC login. That is true locally today, because `.env` carries both values. In the Docker or Vercel production build, uploads start only once the variables above are present there.
- **Without `POSTHOG_PROJECT_ID`:** the build output is the same as before this run, with no maps and no upload.

Env variable names: `POSTHOG_PROJECT_ID` (the on/off switch and project ID), `HOG_PERSONAL_API_KEY` (secret), `HOG_HOST`, and optionally `POSTHOG_RELEASE_VERSION`. `.env.example` documents the three env names, with empty values.

## Verification

- **Command:** `pnpm build` (`react-router build`) with `POSTHOG_PROJECT_ID` present.
- **Result:** exit 0. The first run uploaded **24 symbol sets** (JS chunks with chunk IDs) to project 396636, release `vmlc-website`. A second run reported all 24 already present. No `.map` files remain in `build/`.
- An earlier attempt failed on the SSR build's missing `server/index.js`. The `apply` / `isSsrBuild` gate in `vite.config.ts` fixed it.
- **Not tested:** the build without credentials. By reading the config, upload stays off when `POSTHOG_PROJECT_ID` is unset.
- **Not run:** a Docker build, and `typecheck`.
- No release linking was wired. Exceptions are not tied to a `POSTHOG_RELEASE_ID`.

## How to verify in PostHog

- Trigger an error in the app, then look at https://eu.posthog.com/project/396636/error_tracking.
- Uploaded symbol sets are at https://eu.posthog.com/project/396636/error_tracking/configuration. The 24 from the first build should be listed there.
