import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';

const site = new URL('../', import.meta.url);
const cases = [
  ['', 'Verboheit Mathematics League Competition'],
  ['waitlist', 'Join the waitlist | Verboheit Mathematics League Competition'],
  ['support-us', 'Support the competition | Verboheit Mathematics League Competition'],
  ['volunteers', 'Volunteer with us | Verboheit Mathematics League Competition'],
  ['terms-and-conditions', 'Terms and conditions | Verboheit Mathematics League Competition'],
  ['privacy-policy', 'Privacy policy | Verboheit Mathematics League Competition'],
];

for (const [path, title] of cases) {
  test(`prerendered /${path} exposes social metadata`, async () => {
    const html = await readFile(new URL(`build/client/${path ? `${path}/` : ''}index.html`, site), 'utf8');
    assert.ok(html.includes(`<title>${title}</title>`));
    assert.ok(html.includes(`property="og:title" content="${title}"`));
    assert.ok(html.includes(`name="twitter:title" content="${title}"`));
    assert.ok(html.includes(`property="og:url" content="https://verboheit.org/${path}"`));
    assert.ok(html.includes('property="og:image" content="https://verboheit.org/assets/og-awards-2026.jpg"'));
    assert.match(html, /property="og:description" content="[^"]+"/);
    assert.match(html, /name="twitter:description" content="[^"]+"/);
  });
}

test('SPA fallback and shared image are generated', async () => {
  assert.ok((await readFile(new URL('build/client/__spa-fallback.html', site))).length > 0);
  assert.ok((await readFile(new URL('build/client/assets/og-awards-2026.jpg', site))).length > 0);
});
