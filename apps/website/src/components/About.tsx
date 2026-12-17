import React from 'react';
import { thisDayRecap } from '../competition';
import Picture from './ui/Picture';

export default function About() {
  return (
    <section id="about" aria-labelledby="story-title" className="scroll-mt-20 bg-brand-light">
      <div className="site-width grid items-center gap-8 py-12 md:grid-cols-[2fr_3fr] md:gap-[7%] lg:py-20">
        <figure className="max-w-[24rem] max-md:order-last max-md:flex max-md:items-center max-md:gap-4 md:justify-self-end">
          {/* Founder portrait: square, eye-level, with room above the head. Keep the face legible at 96px on mobile. */}
          <Picture
            src="/assets/tosin.jpg"
            alt="Tosin Ojo"
            width="700"
            height="700"
            widths={[280, 480, 700]}
            sizes="(min-width: 768px) 24rem, 6rem"
            className="aspect-square w-24 object-cover object-top md:w-full"
            loading="lazy"
            decoding="async"
          />
          <figcaption className="text-sm leading-relaxed text-slate-600 md:mt-3">
            <a href="https://www.linkedin.com/in/oluwatosin-ojo-cfa-13a93929/" className="font-semibold text-brand-blue underline underline-offset-4">
              Tosin Ojo
            </a>
            - Founder of Verboheit, Partner at Sahel Capital
          </figcaption>
        </figure>
        <div>
          <h2 id="story-title" className="section-heading">Why Verboheit started the competition</h2>
          <div className="mt-6 max-w-[58ch] space-y-5 text-pretty leading-relaxed text-slate-700 lg:text-lg">
            <p>
              Tosin Ojo completed her secondary education at a Jakande school in Lagos.
              Her career in investment showed her how much of her success depended on
              the mathematical foundations she had built at school.
            </p>
            <p>
              Her experience inspired Verboheit to launch the competition in 2024.
              Its aim is to help students develop the habits of hard work, perseverance
              and thoroughness through mathematics. The six-week
              league gives students time to put those habits into practice and see their
              efforts pay off.
            </p>
          </div>
          <figure className="mt-7 max-w-[54ch] border-l-2 border-brand-cyan pl-5">
            <blockquote
              cite={thisDayRecap}
              className="font-serif text-2xl leading-snug text-brand-blue lg:text-[1.75rem]"
            >
              “When it’s difficult, you need to think about it again, approach it again, not abandon it.”
            </blockquote>
            <figcaption className="mt-3 text-sm text-slate-600">
              Tosin Ojo at the 2026 awards, as reported by{' '}
              <a className="underline underline-offset-4 hover:text-brand-blue" href={thisDayRecap}>
                THISDAY
              </a>
            </figcaption>
          </figure>
        </div>
      </div>
    </section>
  );
}
