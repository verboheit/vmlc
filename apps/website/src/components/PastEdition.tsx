import React from 'react';
import { ArrowUpRight } from 'lucide-react';
import { thisDayRecap } from '../competition';
import Picture from './ui/Picture';

const editions = [
  {
    year: '2024',
    // 2024: first cohort or first prize ceremony. Landscape 3:2, include faces and a recognisable event detail.
    image: '/assets/editions/2024.jpg',
    width: 1642,
    height: 1095,
    alt: 'A student and two presenters hold the 2024 third-place cheque',
    title: 'The league begins in Lagos',
    highlight: 'The first edition drew 150 entries from 25 schools.',
  },
  {
    year: '2025',
    // 2025: students from different schools together. Frame at eye level in 3:2 with space above their heads.
    image: '/assets/editions/2025.jpg',
    width: 1479,
    height: 980,
    alt: 'Two medal recipients talking at the 2025 awards ceremony',
    title: 'More schools join the league',
    highlight: 'In its second year, the competition grew to 215 entries from 42 schools across Lagos.',
  },
  {
    year: '2026',
    // 2026: a student receiving a certificate with the team on stage. Keep faces centred for the 3:2 card crop.
    image: '/assets/2026/edition-2026.jpg',
    width: 1600,
    height: 1280,
    alt: 'A student receiving a certificate with the team at the 2026 Verboheit awards',
    title: 'Beyond Lagos',
    highlight: 'Verboheit welcomed students from outside Lagos for the first time. More than 350 students from 95 schools registered.',
  },
];

export default function PastEditions() {
  return (
    <section id="past-edition" aria-labelledby="history-title" className="site-width scroll-mt-20 py-12 lg:py-20">
      <h2 id="history-title" className="section-heading">Previous editions</h2>
      <ol className="mt-8 grid gap-x-6 gap-y-10 md:grid-cols-3">
        {editions.map(({ year, title, highlight, image, alt, width, height }) => (
          <li key={year}>
            <time dateTime={year} className="flex items-center gap-3 font-serif text-4xl text-brand-blue after:h-px after:grow after:bg-brand-blue/25">
              {year}
            </time>
            <Picture
              src={image}
              alt={alt}
              width={width}
              height={height}
              sizes="(min-width: 768px) 33vw, 100vw"
              loading="lazy"
              decoding="async"
              className="my-5 aspect-[3/2] w-full object-cover object-center"
            />
            <h3 className="text-xl font-semibold tracking-tight">{title}</h3>
            <p className="mt-2 max-w-[45ch] text-pretty leading-relaxed text-slate-700">{highlight}</p>
          </li>
        ))}
      </ol>
      <div className="mt-9 flex flex-wrap gap-x-6 gap-y-3 border-t border-slate-200 pt-5 text-sm">
        <a href="https://retreev.app/verboheit-mlc" className="editorial-link mr-auto">
          View 2026 event photos <ArrowUpRight size={16} aria-hidden="true" />
        </a>
        <span className="text-slate-600">In the press</span>
        <a href="https://businessday.ng/bd-weekender/article/nigerias-young-geniuses-shine-at-2026-verboheit-mathematics-award-competition/" className="editorial-link">
          BusinessDay <ArrowUpRight size={16} aria-hidden="true" />
        </a>
        <a href={thisDayRecap} className="editorial-link">
          THISDAY <ArrowUpRight size={16} aria-hidden="true" />
        </a>
      </div>
    </section>
  );
}
