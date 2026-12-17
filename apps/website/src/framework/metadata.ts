const awards = {
  file: 'og-awards-2026.jpg',
  alt: 'The Verboheit Mathematics League Competition 3.0 awards backdrop framed by blue balloons',
};

const cards: Record<string, typeof awards> = {
  '/': { file: 'og-home.jpg', alt: 'Verboheit Mathematics League Competition: a gold trophy surrounded by maths symbols.' },
  '/waitlist': { file: 'og-waitlist.jpg', alt: 'Join the waitlist: a registration reminder in an open envelope.' },
  '/volunteers': { file: 'og-volunteers.jpg', alt: 'Volunteer with us: two smiling Verboheit volunteers on event badges.' },
  '/faqs': { file: 'og-faqs.jpg', alt: 'Competition FAQs: speech bubbles with a question mark and three dots.' },
};

export function socialMeta(path: string, title: string, description: string) {
  const { file, alt: imageAlt } = cards[path] ?? awards;
  const image = `https://verboheit.org/assets/${file}`;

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
