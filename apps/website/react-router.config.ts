import type { Config } from '@react-router/dev/config';

export default {
  appDirectory: 'src/framework',
  ssr: false,
  prerender: [
    '/',
    '/waitlist',
    '/support-us',
    '/volunteers',
    '/faqs',
    '/terms-and-conditions',
    '/privacy-policy',
  ],
} satisfies Config;
