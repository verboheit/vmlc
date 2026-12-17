import React from 'react';
import { Links, Meta, Outlet, Scripts, ScrollRestoration, isRouteErrorResponse, useRouteError } from 'react-router';
import Header from '../components/Header';
import Footer from '../components/Footer';
import ScrollToTop from '../components/ScrollToTop';
import stylesheet from '../index.css?url';
import { socialMeta } from './metadata';
import { posthog } from '../utils/posthog';

export const meta = () => socialMeta('/', 'Verboheit Mathematics League Competition', 'An annual mathematics competition for senior secondary school students in Nigeria. Free to enter.');

export function links() {
  return [
    { rel: 'icon', type: 'image/svg+xml', href: '/assets/favicon.svg' },
    { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
    { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossOrigin: 'anonymous' as const },
    { rel: 'stylesheet', href: 'https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=Source+Serif+Pro:wght@400;700&display=swap' },
    { rel: 'stylesheet', href: stylesheet },
  ];
}

// Global error boundary: errors thrown while rendering or in loaders/actions
// are caught by React Router, so report them to PostHog from here.
export function ErrorBoundary() {
  const error = useRouteError();

  React.useEffect(() => {
    if (typeof window !== 'undefined') {
      posthog.captureException(error);
    }
  }, [error]);

  const message = isRouteErrorResponse(error)
    ? `${error.status} ${error.statusText}`
    : 'Something went wrong.';

  return (
    <html lang="en">
      <head>
        <meta charSet="UTF-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1.0" />
        <title>Error</title>
        <Meta />
        <Links />
      </head>
      <body>
        <main className="mx-auto max-w-xl p-8 font-sans text-slate-800">
          <h1 className="text-2xl font-bold">{message}</h1>
          <p className="mt-4"><a href="/" className="underline">Back to home</a></p>
        </main>
        <Scripts />
      </body>
    </html>
  );
}

export default function Root() {
  return (
    <html lang="en">
      <head>
        <meta charSet="UTF-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1.0" />
        <Meta />
        <Links />
      </head>
      <body>
        <ScrollToTop />
        <div className="min-h-screen bg-white font-sans text-slate-800">
          <a href="#main-content" className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-[60] focus:rounded focus:bg-brand-blue focus:px-4 focus:py-3 focus:font-semibold focus:text-white focus:outline-2 focus:outline-offset-4 focus:outline-brand-blue">
            Skip to content
          </a>
          <Header />
          <main id="main-content" tabIndex={-1} className="focus:outline-none"><Outlet /></main>
          <Footer />
        </div>
        <ScrollRestoration />
        <Scripts />
      </body>
    </html>
  );
}
