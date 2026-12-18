import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { defineConfig, loadEnv } from 'vite';
import { reactRouter } from '@react-router/dev/vite';
import tailwindcss from '@tailwindcss/vite';
import posthog from '@posthog/rollup-plugin';
import type volunteers from './src/content/volunteers.json';

const volunteerFile = fileURLToPath(new URL('./src/content/volunteers.json', import.meta.url));

export default defineConfig(({ mode, isSsrBuild }) => {
  // Vite doesn't put non-VITE_ vars in process.env, so load the upload settings here.
  process.env = { ...process.env, ...loadEnv(mode, process.cwd(), '') };
  // The project ID is the switch for source map upload: builds without it (teammate
  // checkouts, pull requests) skip the upload and build as before.
  const uploadSourcemaps = Boolean(process.env.POSTHOG_PROJECT_ID);

  return {
    build: {
      // Browser bundles only: emit maps when they will be uploaded (the plugin deletes
      // them afterwards). The SSR build is discarded because `ssr` is false.
      sourcemap: uploadSourcemaps && !isSsrBuild,
    },
    plugins: [
      reactRouter(),
      tailwindcss(),
      {
        ...posthog({
          projectId: process.env.POSTHOG_PROJECT_ID,
          sourcemaps: {
            enabled: uploadSourcemaps,
            releaseName: 'vmlc-website',
            // Set by the Docker build, which has no .git or CI git variables to detect it from.
            releaseVersion: process.env.POSTHOG_RELEASE_VERSION || undefined,
            deleteAfterUpload: true,
          },
        }),
        // Skip the SSR build: react-router removes its output when `ssr` is false.
        apply: (_config, { command }) => command === 'build' && !isSsrBuild,
      },
      {
        name: 'public-volunteer-content',
        enforce: 'pre',
        async load(id) {
          if (id.split('?')[0] !== volunteerFile) return;
          // Exclude drafts and internal roles before Vite bundles the JSON for browsers.
          const data: typeof volunteers = JSON.parse(await readFile(volunteerFile, 'utf8'));
          return JSON.stringify({
            profiles: data.profiles.filter(p => p.published === true)
              .map(({ name, photo, linkedIn, published }) => ({ name, photo, linkedIn, published })),
            quotes: data.quotes.filter(q => q.published === true),
          });
        },
      },
    ],
    server: {
      proxy: { '/api': 'http://127.0.0.1:8080' },
    },
  };
});
