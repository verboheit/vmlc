import React from 'react';
import { ArrowRight } from 'lucide-react';
import { Link } from 'react-router-dom';
import Picture from './ui/Picture';

export default function Partners() {
  return (
    <>
      <section className="site-width grid items-center gap-8 py-12 md:grid-cols-[1.15fr_1fr] lg:gap-16 lg:py-20">
        {/* People behind the competition: two volunteers sharing a phone moment; faces stay centred for the square tablet crop. */}
        <figure className="max-md:order-last">
          <Picture
            src="/assets/2026/partners.jpg"
            alt="Two volunteers looking at a phone together at the 2026 Verboheit awards"
            width="1600"
            height="1280"
            sizes="(min-width: 768px) 48vw, 100vw"
            loading="lazy"
            decoding="async"
            className="aspect-[3/2] w-full object-cover object-center md:aspect-square lg:aspect-[3/2]"
          />
          <figcaption className="sr-only">Volunteers at the 2026 Verboheit awards</figcaption>
        </figure>
        <div>
          <h2 className="section-heading">The people behind the competition</h2>
          <p className="mt-5 max-w-prose text-lg leading-relaxed text-slate-700">
            Every week of the league runs on the time and energy of volunteers. They prepare
            questions, keep the portal running and help students and families find their way.
          </p>
          <Link to="/volunteers" className="editorial-link mt-5">
            Explore volunteering <ArrowRight size={17} aria-hidden="true" />
          </Link>
        </div>
      </section>
      <section className="bg-brand-light">
        <div className="site-width flex flex-wrap items-center justify-between gap-5 py-10">
          <div>
            <h2 className="section-heading">Partner with us</h2>
            <p className="mt-3 text-lg text-slate-700">Help keep the competition free for students by sponsoring the league.</p>
          </div>
          <Link to="/support-us" className="editorial-link">
            Become a sponsor <ArrowRight size={17} aria-hidden="true" />
          </Link>
        </div>
      </section>
    </>
  );
}
