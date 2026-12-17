import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';

const site = new URL('../', import.meta.url);
const cases = [
  ['', 'Verboheit Mathematics League Competition', 'og-home.jpg'],
  ['waitlist', 'Join the waitlist | Verboheit Mathematics League Competition', 'og-waitlist.jpg'],
  ['support-us', 'Support the competition | Verboheit Mathematics League Competition', 'og-awards-2026.jpg'],
  ['volunteers', 'Volunteer with us | Verboheit Mathematics League Competition', 'og-volunteers.jpg'],
  ['faqs', 'Frequently asked questions | Verboheit Mathematics League Competition', 'og-faqs.jpg'],
  ['terms-and-conditions', 'Terms and conditions | Verboheit Mathematics League Competition', 'og-awards-2026.jpg'],
  ['privacy-policy', 'Privacy policy | Verboheit Mathematics League Competition', 'og-awards-2026.jpg'],
];

for (const [path, title, file] of cases) {
  test(`prerendered /${path} exposes social metadata`, async () => {
    const html = await readFile(new URL(`build/client/${path ? `${path}/` : ''}index.html`, site), 'utf8');
    assert.ok(html.includes(`<title>${title}</title>`));
    assert.ok(html.includes(`property="og:title" content="${title}"`));
    assert.ok(html.includes(`name="twitter:title" content="${title}"`));
    assert.ok(html.includes(`property="og:url" content="https://verboheit.org/${path}"`));
    const image = `https://verboheit.org/assets/${file}`;
    assert.ok(html.includes(`property="og:image" content="${image}"`));
    assert.ok(html.includes(`name="twitter:image" content="${image}"`));
    const alt = html.match(/property="og:image:alt" content="([^"]+)"/)?.[1];
    assert.ok(alt);
    assert.ok(html.includes(`name="twitter:image:alt" content="${alt}"`));
    assert.ok((await readFile(new URL(`build/client/assets/${file}`, site))).length > 0);
    assert.match(html, /property="og:description" content="[^"]+"/);
    assert.match(html, /name="twitter:description" content="[^"]+"/);
  });
}

test('FAQs are available at the shareable URL and the original homepage anchor', async () => {
  for (const path of ['index.html', 'faqs/index.html']) {
    const html = await readFile(new URL(`build/client/${path}`, site), 'utf8');
    assert.ok(html.includes('id="faqs"'));
    assert.ok(html.includes('Who can participate in the competition?'));
  }
});

test('SPA fallback is generated', async () => {
  assert.ok((await readFile(new URL('build/client/__spa-fallback.html', site))).length > 0);
});
