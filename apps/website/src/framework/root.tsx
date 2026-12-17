import React from 'react';
import { Links, Meta, Outlet, Scripts, ScrollRestoration } from 'react-router';
import Header from '../components/Header';
import Footer from '../components/Footer';
import ScrollToTop from '../components/ScrollToTop';
import stylesheet from '../index.css?url';
import { socialMeta } from './metadata';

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
