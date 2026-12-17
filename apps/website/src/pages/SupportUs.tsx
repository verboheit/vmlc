import { env } from '../env';
import React from 'react';
import { ArrowUpRight } from 'lucide-react';
import { Link } from 'react-router-dom';
import Button from '../components/ui/Button';
import Picture from '../components/ui/Picture';
import { usePageMeta } from '../utils/seo';
import { posthog } from '../utils/posthog';

const contactEmail = env.email;
const packUrl = `mailto:${contactEmail}?subject=${encodeURIComponent('Verboheit sponsorship pack request')}`;

const impactStats = [
  ['350+', 'students registered in 2026'],
  ['95', 'schools reached in 2026'],
  ['6', 'weeks of league quizzes'],
  ['Free', 'entry for every student'],
];

const whatSupportFunds = [
  [
    'Exam papers and platform',
    'We write, review and run the online screening test and six weekly league quizzes.',
  ],
  [
    'Prizes and certificates',
    'Cash prizes for the top three students, the Dipo Olomofe Prize for the highest-ranked public school student, and certificates for everyone who completes the league.',
  ],
  [
    'The in-person final',
    'Venue, logistics and transport for finalists travelling to Lagos for the final exam.',
  ],
  [
    'Outreach to schools',
    'Reach more schools and families, especially public schools, so more students can take part.',
  ],
];

const waysToHelp = [
  ['Sponsorship', 'Underwrite the costs that keep the competition free — from exam papers and the portal to prizes and the final.'],
  ['Partnership', 'Bring schools, venues, mentors or programmes into the league and help us widen access.'],
  ['Media & publicity', 'Amplify the students’ stories and help us reach more schools, parents and supporters.'],
  ['In-kind support', 'Donate devices, printing, venues, refreshments or professional skills.'],
  ['Something else', 'Have another idea, resource or skill to offer? We would love to hear it.'],
];

export default function SupportUs() {
  usePageMeta({
    title: 'Support the competition | Verboheit Mathematics League Competition',
    description: 'Sponsor, partner with or help publicise the Verboheit Mathematics League Competition to keep it free for students.',
  });

  return (
    <>
      <section className="site-width grid items-center gap-8 py-10 md:grid-cols-[1fr_1.15fr] lg:gap-16 lg:py-16">
        <div>
          <p className="mb-4 text-sm font-semibold tracking-wide text-brand-blue before:mr-3 before:inline-block before:h-px before:w-10 before:align-middle before:bg-brand-cyan">Edtion 4.0 · 2027</p>
          <h1 className="section-heading">Support the competition</h1>
          <p className="mt-5 max-w-[44ch] text-pretty text-lg leading-relaxed text-slate-700">
            Every year, students across Lagos, Ogun, Rivers and Abuja sit the Verboheit Mathematics
            League Competition free of charge. Sponsors, partners and advocates make that possible.
          </p>
          <p className="mt-4 max-w-[44ch] text-pretty text-lg leading-relaxed text-slate-700">
            Whether you can fund a stage, partner on outreach or help spread the word, we would
            love to hear from you.
          </p>
          <Button href="#inquiry" className="mt-6 gap-3" onClick={() => posthog.capture('support_contact_clicked', { location: 'hero' })}>
            Start a conversation <ArrowUpRight size={18} aria-hidden="true" />
          </Button>
          <div className="mt-5">
            <a className="editorial-link" href={packUrl} onClick={() => posthog.capture('sponsorship_pack_requested')}>
              Request the sponsorship pack <ArrowUpRight size={16} aria-hidden="true" />
            </a>
          </div>
        </div>
        <figure className="min-w-0">
          <Picture
            src="/assets/2026/support-us.jpg"
            alt="A guardian and two students holding a certificate at the 2026 Verboheit awards"
            width="1600"
            height="1069"
            sizes="(min-width: 768px) 50vw, 100vw"
            className="aspect-[3/2] w-full object-cover object-center"
            fetchPriority="high"
          />
          <figcaption className="sr-only">The 2026 Verboheit awards ceremony</figcaption>
        </figure>
      </section>

      <section className="bg-brand-light">
        <div className="site-width grid gap-8 py-12 lg:grid-cols-[1fr_1.15fr] lg:gap-16 lg:py-16">
          <div>
            <h2 className="section-heading">What your support makes possible</h2>
            <p className="mt-4 max-w-[42ch] text-lg leading-relaxed text-slate-700">
              The competition is free to enter because partners cover the work behind every edition.
              Here is where your contribution goes.
            </p>
            <dl className="mt-8 grid grid-cols-2 gap-x-6 gap-y-5 border-y border-brand-blue/20 py-6">
              {impactStats.map(([value, label]) => (
                <div key={label}>
                  <dt className="font-serif text-3xl leading-none text-brand-blue">{value}</dt>
                  <dd className="mt-2 text-sm leading-snug text-slate-600">{label}</dd>
                </div>
              ))}
            </dl>
          </div>
          <dl className="divide-y divide-brand-blue/20 border-y border-brand-blue/20">
            {whatSupportFunds.map(([name, description]) => (
              <div key={name} className="grid gap-2 py-5 sm:grid-cols-[10rem_1fr]">
                <dt className="font-semibold text-brand-blue">{name}</dt>
                <dd className="leading-relaxed text-slate-700">{description}</dd>
              </div>
            ))}
          </dl>
        </div>
      </section>

      <section className="site-width py-12 lg:py-16">
        <div className="grid gap-7 lg:grid-cols-[1fr_1.15fr] lg:gap-16">
          <div>
            <h2 className="section-heading">Ways to partner</h2>
            <p className="mt-4 max-w-[42ch] text-lg leading-relaxed text-slate-700">
              Support takes many forms. Tell us what you have in mind and we will find the best
              way to work together.
            </p>
            <p className="mt-4 max-w-[42ch] text-lg leading-relaxed text-slate-700">
              Not in a position to sponsor? You can{' '}
              <Link to="/volunteers" className="editorial-link">volunteer your time</Link> instead.
            </p>
          </div>
          <dl className="divide-y divide-brand-blue/20 border-y border-brand-blue/20">
            {waysToHelp.map(([name, description]) => (
              <div key={name} className="grid gap-2 py-5 sm:grid-cols-[10rem_1fr]">
                <dt className="font-semibold text-brand-blue">{name}</dt>
                <dd className="leading-relaxed text-slate-700">{description}</dd>
              </div>
            ))}
          </dl>
        </div>
      </section>

      <section
        id="inquiry"
        className="site-width grid scroll-mt-20 gap-8 border-t border-brand-blue/20 py-12 lg:grid-cols-[1fr_1.15fr] lg:gap-16 lg:py-16"
      >
        <div>
          <h2 className="section-heading">Get in touch</h2>
          <p className="mt-4 max-w-[44ch] text-lg leading-relaxed text-slate-700">
            Share a few details about you or your organisation and how you would like to support
            the competition. We usually reply within a few working days.
          </p>
          <h3 className="mt-7 text-xl font-semibold">What happens next?</h3>
          <p className="mt-3 max-w-[44ch] text-lg leading-relaxed text-slate-700">
            We will reply to arrange a conversation, share our sponsorship pack and agree how you
            would like to help. If you already have a specific proposal, include it in your message.
          </p>
        </div>
        <div className="rounded bg-brand-light p-6 sm:p-8">
          <h3 className="font-serif text-2xl text-brand-blue">Contact the team</h3>
          <p className="mt-3 leading-relaxed text-slate-700">
            For sponsorship, partnership or media inquiries, send us an email and we will get
            back to you.
          </p>
          <Button href={`mailto:${contactEmail}`} className="mt-5 break-all" onClick={() => posthog.capture('support_contact_clicked', { location: 'contact_section' })}>
            {contactEmail} <ArrowUpRight size={18} aria-hidden="true" />
          </Button>
        </div>
      </section>
    </>
  );
}
