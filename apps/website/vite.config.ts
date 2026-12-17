import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vite';
import { reactRouter } from '@react-router/dev/vite';
import tailwindcss from '@tailwindcss/vite';
import type volunteers from './src/content/volunteers.json';

const volunteerFile = fileURLToPath(new URL('./src/content/volunteers.json', import.meta.url));

export default defineConfig({
  plugins: [
    reactRouter(),
    tailwindcss(),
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
});
