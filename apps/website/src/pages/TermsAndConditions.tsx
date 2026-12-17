import React from 'react';
import { env } from '../env';
import { usePageMeta } from '../utils/seo';

const sectionHeading =
  'mb-4 flex items-baseline gap-4 text-xl font-semibold tracking-tight text-ink';

const bodyText = 'leading-relaxed text-slate-700';

export default function TermsAndConditions() {
  usePageMeta({
    title: 'Terms and conditions | Verboheit Mathematics League Competition',
    description: 'Terms and conditions for using the Verboheit Mathematics League Competition platform.',
  });

  return (
    <div className="site-width py-12 lg:py-16">
      <div className="grid gap-8 lg:grid-cols-[1fr_1.15fr] lg:gap-16">
        <div className="lg:sticky lg:top-28 lg:self-start">
          <p className="mb-4 text-sm font-semibold tracking-wide text-brand-blue before:mr-3 before:inline-block before:h-px before:w-10 before:align-middle before:bg-brand-cyan">
            Legal
          </p>
          <h1 className="section-heading">Terms and conditions</h1>
          <p className="mt-5 text-lg text-slate-700">Effective 1 December 2025</p>
        </div>

        <div className="border-t border-brand-blue/20">
          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">1</span>
              Acceptance of terms
            </h2>
            <p className={bodyText}>
              By creating an account or using this platform, you agree to follow these terms and any updates we
              make to them.
            </p>
          </section>

          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">2</span>
              Who can use this platform
            </h2>
            <ul className={`list-disc space-y-2 pl-5 ${bodyText}`}>
              <li><span className="font-semibold text-brand-blue">Candidates:</span> Students officially registering for the Verboheit Mathematics League Competition.</li>
              <li><span className="font-semibold text-brand-blue">Staff:</span> Approved volunteers or administrators helping to organize and manage the competition.</li>
            </ul>
          </section>

          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">3</span>
              Your responsibilities
            </h2>
            <p className={`mb-4 ${bodyText}`}>You agree to:</p>
            <ul className={`list-disc space-y-2 pl-5 ${bodyText}`}>
              <li>Provide accurate, up-to-date information.</li>
              <li>Keep your login details secure.</li>
              <li>Use the portal only for competition-related purposes.</li>
              <li>Avoid cheating, impersonation, or any unauthorized access.</li>
            </ul>
          </section>

          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">4</span>
              Competition rules
            </h2>
            <p className={bodyText}>
              All participants must follow the official competition guidelines. Any violation (e.g., cheating,
              falsifying details, or sharing restricted content) may lead to disqualification or suspension.
            </p>
          </section>

          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">5</span>
              Intellectual property
            </h2>
            <p className={bodyText}>
              All Verboheit content—including text, graphics, and branding—belongs to the organizers. You may
              not copy, modify, or distribute materials without written permission.
            </p>
          </section>

          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">6</span>
              Limitation of liability
            </h2>
            <p className={bodyText}>
              We work hard to keep the portal reliable, but we can’t guarantee uninterrupted access. Verboheit is not
              responsible for data loss, connection issues, or any damages arising from use of the platform.
            </p>
          </section>

          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">7</span>
              Changes to these terms
            </h2>
            <p className={bodyText}>
              We may update these terms occasionally. If that happens, we’ll post a notice on the site or email you.
            </p>
          </section>

          <section className="mt-7 rounded bg-brand-light p-5 sm:p-8">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">8</span>
              Contact
            </h2>
            <p className={bodyText}>
              Questions? Contact <a href={`mailto:${env.email}`} className="editorial-link break-all">{env.email}</a>
            </p>
          </section>
        </div>
      </div>
    </div>
  );
}
