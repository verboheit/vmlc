import React from 'react';
import { ArrowRight, CalendarDays } from 'lucide-react';
import Button from './ui/Button';
import Picture from './ui/Picture';

export default function Hero() {
  return (
    <section className="site-width grid items-center gap-7 py-8 sm:py-12 md:grid-cols-[0.91fr_1.09fr] lg:gap-12 lg:py-14">
      <div>
        <p className="mb-5 flex items-center gap-3 text-sm font-semibold tracking-wide before:h-px before:w-10 before:bg-brand-cyan text-brand-blue">Edtion 4.0 · 2027</p>
        <h1 className="font-serif text-[clamp(1.875rem,9.8vw,4rem)] leading-[1.06] tracking-[-0.035em] text-brand-blue md:text-[clamp(2rem,4.55vw,4.1rem)]">
          Verboheit<br />
          Mathematics<br />
          League Competition
        </h1>
        <p className="mt-5 max-w-[36ch] text-pretty text-lg leading-relaxed text-slate-700 lg:text-xl">
          An annual mathematics competition for senior secondary school students in Nigeria. Free to enter.
        </p>
        <p className="mt-5 flex items-center gap-2.5 text-sm sm:text-base">
          <CalendarDays size={19} className="shrink-0 text-brand-blue" aria-hidden="true" />
          <span>Registration opens on <time dateTime="2027-01-04" className="font-semibold whitespace-nowrap">4 January 2027</time></span>
        </p>
        <Button to="/waitlist" className="mt-6 min-h-12 gap-6">
          Join the waitlist <ArrowRight size={19} aria-hidden="true" />
        </Button>
      </div>
      <figure className="min-w-0">
        {/* Hero: a wide 16:9 group photo of students and volunteers. Keep faces away from the edges. Update caption and alt together. */}
        <Picture
          src="/assets/hero.jpg"
          alt="Students and volunteers standing together at the 2026 Verboheit awards ceremony"
          width="1600"
          height="900"
          sizes="(min-width: 768px) 50vw, 100vw"
          className="aspect-[16/9] w-full object-cover object-center"
          fetchPriority="high"
        />
        <figcaption className="sr-only">Students and volunteers at the 2026 Verboheit awards ceremony</figcaption>
      </figure>
    </section>
  );
}
