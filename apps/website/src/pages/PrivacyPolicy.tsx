import React from 'react';
import { env } from '../env';
import { usePageMeta } from '../utils/seo';

const sectionHeading =
  'mb-4 flex items-baseline gap-4 text-xl font-semibold tracking-tight text-ink';

const bodyText = 'leading-relaxed text-slate-700';

export default function PrivacyPolicy() {
  usePageMeta({
    title: 'Privacy policy | Verboheit Mathematics League Competition',
    description: 'How Verboheit collects, uses and protects personal data for the Verboheit Mathematics League Competition.',
  });

  return (
    <div className="site-width py-12 lg:py-16">
      <div className="grid gap-8 lg:grid-cols-[1fr_1.15fr] lg:gap-16">
        <div className="lg:sticky lg:top-28 lg:self-start">
          <p className="mb-4 text-sm font-semibold tracking-wide text-brand-blue before:mr-3 before:inline-block before:h-px before:w-10 before:align-middle before:bg-brand-cyan">
            Legal
          </p>
          <h1 className="section-heading">Privacy policy</h1>
          <p className="mt-5 text-lg text-slate-700">Effective 1 December 2025</p>
        </div>

        <div className="border-t border-brand-blue/20">
          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">1</span>
              What we collect
            </h2>
            <p className={`mb-4 ${bodyText}`}>When you use this platform, we may collect:</p>
            <ul className={`list-disc space-y-2 pl-5 ${bodyText}`}>
              <li><span className="font-semibold text-brand-blue">Waitlist:</span> Email address, whether you are a student or a parent or guardian, and your phone number if you provide it. We use these details to manage the waitlist and send registration updates by email.</li>
              <li><span className="font-semibold text-brand-blue">Support inquiries:</span> Name, email address, organisation, phone number if you provide it, and your message. We use these details to respond to sponsorship, partnership and media inquiries.</li>
              <li><span className="font-semibold text-brand-blue">Personal details:</span> Name, email, school, phone number, ID card, facial scan, school ID card or report card for candidates, utility bill for staff.</li>
              <li><span className="font-semibold text-brand-blue">Competition-related data:</span> Registration info, exam performance.</li>
              <li><span className="font-semibold text-brand-blue">Technical data:</span> IP address, device type, browser.</li>
            </ul>
          </section>

          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">2</span>
              Why we collect it
            </h2>
            <p className={`mb-4 ${bodyText}`}>We use your information to:</p>
            <ul className={`list-disc space-y-2 pl-5 ${bodyText}`}>
              <li>Register and verify your account and identity.</li>
              <li>Use your facial image strictly for identity verification and to ensure competition integrity.</li>
              <li>Manage your participation in the competition.</li>
              <li>Communicate updates and results.</li>
              <li>Improve the platform experience.</li>
              <li>Respond to support, partnership and media inquiries.</li>
              <li>(If you agree) share updates or educational content about future events.</li>
            </ul>
          </section>

          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">3</span>
              How we protect your data
            </h2>
            <p className={bodyText}>
              We use reasonable technical and organizational measures to protect your data from loss, misuse, or
              unauthorized access.
            </p>
          </section>

          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">4</span>
              Who we share data with
            </h2>
            <p className={bodyText}>
              We only share data with trusted partners who help us operate the competition—such as email or
              hosting providers. <span className="font-semibold text-ink">We never sell your information.</span>
            </p>
          </section>

          <section className="border-b border-brand-blue/20 py-7">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">5</span>
              How long we keep your data
            </h2>
            <p className={bodyText}>
              Your data is kept only for as long as necessary to run the competition and meet legal obligations.
              Afterward, it may be securely deleted or anonymized.
            </p>
          </section>

          <section className="mt-7 rounded bg-brand-light p-5 sm:p-8">
            <h2 className={sectionHeading}>
              <span aria-hidden="true" className="font-serif text-2xl text-brand-blue">6</span>
              Your rights
            </h2>
            <p className={bodyText}>
              You can request to access, update, or delete your personal data anytime by contacting{' '}
              <a href={`mailto:${env.email}`} className="editorial-link break-all">{env.email}</a>
            </p>
          </section>
        </div>
      </div>
    </div>
  );
}
