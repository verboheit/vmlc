import React from 'react';
import { stages } from '../competition';
import Picture from './ui/Picture';

export default function Stages() {
  return (
    <section id="stages" className="site-width scroll-mt-20 py-12 lg:py-20">
      <h2 className="section-heading">How the competition works</h2>
      <div className="mt-7 grid gap-8 lg:grid-cols-[1fr_1.15fr] lg:items-center lg:gap-16">
        <div>
          <p className="max-w-prose text-lg leading-relaxed text-slate-700">
            Students can take the online tests on a smartphone or computer. They’ll need an internet
            connection and a working camera.
          </p>
          <ol className="mt-7 divide-y divide-brand-blue/20 border-y border-brand-blue/20">
            {stages.map(({ title, description }, index) => (
              <li key={title} className="flex gap-5 py-5">
                <span aria-hidden="true" className="font-serif text-3xl leading-none text-brand-blue">0{index + 1}</span>
                <div>
                  <h3 className="text-xl font-semibold tracking-tight">{title}</h3>
                  <p className="mt-1.5 max-w-prose leading-relaxed text-slate-700">{description}</p>
                </div>
              </li>
            ))}
          </ol>
        </div>
        {/* Stages: a candidate listening at the 2026 awards. Keep the student centred for the square desktop crop. */}
        <figure>
          <Picture
            src="/assets/2026/stages.jpg"
            alt="A student listening at the 2026 Verboheit awards ceremony"
            width="1600"
            height="1069"
            sizes="(min-width: 1024px) 50vw, 100vw"
            loading="lazy"
            decoding="async"
            className="aspect-[3/2] w-full object-cover object-center lg:aspect-square"
          />
          <figcaption className="sr-only">The 2026 Verboheit awards ceremony</figcaption>
        </figure>
      </div>
    </section>
  );
}
