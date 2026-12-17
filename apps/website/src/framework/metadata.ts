const image = 'https://verboheit.org/assets/og-awards-2026.jpg';
const imageAlt = 'The Verboheit Mathematics League Competition 3.0 awards backdrop framed by blue balloons';

export function socialMeta(path: string, title: string, description: string) {
  return [
    { title },
    { name: 'description', content: description },
    { property: 'og:type', content: 'website' },
    { property: 'og:title', content: title },
    { property: 'og:description', content: description },
    { property: 'og:url', content: `https://verboheit.org${path}` },
    { property: 'og:site_name', content: 'Verboheit Mathematics League Competition' },
    { property: 'og:image', content: image },
    { property: 'og:image:width', content: '1200' },
    { property: 'og:image:height', content: '630' },
    { property: 'og:image:alt', content: imageAlt },
    { name: 'twitter:card', content: 'summary_large_image' },
    { name: 'twitter:title', content: title },
    { name: 'twitter:description', content: description },
    { name: 'twitter:image', content: image },
    { name: 'twitter:image:alt', content: imageAlt },
  ];
}
