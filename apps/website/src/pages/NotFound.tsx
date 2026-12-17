import React from 'react';
import { ArrowLeft } from 'lucide-react';
import Button from '../components/ui/Button';
import { usePageMeta } from '../utils/seo';

export default function NotFound() {
  usePageMeta({
    title: 'Page not found | Verboheit Mathematics League Competition',
    description: 'The page you are looking for could not be found.',
  });

  return (
    <section className="site-width grid min-h-[50vh] place-content-center gap-5 py-16 text-center">
      <p className="font-serif text-5xl text-brand-blue sm:text-6xl">404</p>
      <h1 className="section-heading">Page not found</h1>
      <p className="mx-auto max-w-prose text-lg leading-relaxed text-slate-700">
        The page you are looking for may have moved or no longer exists.
      </p>
      <Button to="/" className="mx-auto mt-2 min-h-12 gap-3">
        <ArrowLeft size={18} aria-hidden="true" /> Back to home
      </Button>
    </section>
  );
}
