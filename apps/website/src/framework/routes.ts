import { index, route, type RouteConfig } from '@react-router/dev/routes';

export default [
  index('routes/home.tsx'),
  route('waitlist', 'routes/waitlist.tsx'),
  route('support-us', 'routes/support-us.tsx'),
  route('volunteers', 'routes/volunteers.tsx'),
  route('terms-and-conditions', 'routes/terms-and-conditions.tsx'),
  route('privacy-policy', 'routes/privacy-policy.tsx'),
  route('register', 'routes/register.tsx'),
  route('pre-register', 'routes/pre-register.tsx'),
  route('faqs', 'routes/faqs.tsx'),
  route('*', 'routes/not-found.tsx'),
] satisfies RouteConfig;
