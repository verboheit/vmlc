import { env } from '../env';
import React from 'react';
import { ArrowUpRight } from 'lucide-react';
import Button from '../components/ui/Button';
import Picture from '../components/ui/Picture';
import { volunteerProfiles, volunteerQuotes } from '../volunteers';
import { usePageMeta } from '../utils/seo';
import { posthog } from '../utils/posthog';

const teams = [
  ['Tech', 'Build and maintain the technology that powers the competition.'],
  ['Publicity', 'Tell the Verboheit story and help us reach more students, parents and schools.'],
  ['People Relations', 'Help volunteers feel welcome, connected and supported throughout the competition.'],
  ['Exams', 'Develop and review mathematics questions and help keep assessments fair.'],
  ['And more…', 'Have something else in mind? We’d love to hear from you.'],
];

const showVolunteers = env.showVolunteers;
const email = env.email;
const subject = 'Volunteering for Verboheit MLC 4.0';
const formUrl = env.volunteerFormUrl;

export default function Volunteers() {
  usePageMeta({
    title: 'Volunteer with us | Verboheit Mathematics League Competition',
    description: 'Help make the Verboheit Mathematics League Competition happen. Find out how you can contribute your time and skills.',
  });

  return (
    <>
      <section className="site-width grid items-center gap-8 py-10 md:grid-cols-[1fr_1.15fr] lg:gap-16 lg:py-16">
        <div>
          <p className="mb-4 text-sm font-semibold tracking-wide text-brand-blue before:mr-3 before:inline-block before:h-px before:w-10 before:align-middle before:bg-brand-cyan">Edtion 4.0 · 2027</p>
          <h1 className="section-heading">Volunteer with us</h1>
          <p className="mt-5 max-w-[44ch] text-pretty text-lg leading-relaxed text-slate-700">
            Behind every edition of the Verboheit Mathematics League Competition is a community
            of volunteers who give their time, skills and energy to make it happen.
          </p>
          <p className="mt-4 max-w-[44ch] text-pretty text-lg leading-relaxed text-slate-700">
            Many of us are undergraduates or recent graduates, but everyone is welcome.
          </p>
          <a className="editorial-link mt-6" href="#join">How to join ↓</a>
        </div>
        <figure>
          <Picture
            src="/assets/2026/volunteers-hero.jpg"
            alt="A volunteer speaking into a microphone at the 2026 Verboheit awards ceremony"
            width="1600"
            height="1280"
            sizes="(min-width: 768px) 55vw, 100vw"
            className="aspect-3/2 w-full object-cover object-center"
          />
          <figcaption className="sr-only">Volunteers at the 2026 Verboheit awards</figcaption>
        </figure>
      </section>
      <section className="bg-brand-light">
        <div className="site-width grid gap-8 py-12 lg:grid-cols-[1fr_1.15fr] lg:gap-16 lg:py-16">
          <div>
            <h2 className="section-heading">Where you can help</h2>
            <p className="mt-4 max-w-[42ch] text-lg leading-relaxed text-slate-700">
              There are many ways to contribute. Whatever your background or experience, we’ll help you find a place on the team.
            </p>
            <Picture
              src="/assets/2026/volunteers-working.jpg"
              alt="Volunteers folding blue league shirts at the 2026 Verboheit awards"
              width="1600"
              height="1280"
              sizes="(min-width: 640px) 28rem, 100vw"
              loading="lazy"
              decoding="async"
              className="mt-7 aspect-16/10 w-full max-w-md object-cover object-center"
            />
          </div>
          <dl className="divide-y divide-brand-blue/20 border-y border-brand-blue/20">
            {teams.map(([name, description]) => (
              <div key={name} className="grid gap-2 py-5 sm:grid-cols-[10rem_1fr]">
                <dt className="font-semibold text-brand-blue">{name}</dt>
                <dd className="leading-relaxed text-slate-700">{description}</dd>
              </div>
            ))}
          </dl>
        </div>
      </section>
      <section className="site-width py-12 lg:py-16">
        <div className="grid gap-5 lg:grid-cols-[1fr_1.15fr] lg:gap-16">
          <h2 className="section-heading">Why we volunteer</h2>
          <p className="max-w-prose text-lg leading-relaxed text-slate-700">
            We believe a little of our time can make a difference in a student’s life.
            Volunteering gives us a chance to put our skills to good use, learn from one
            another and contribute to something we care about.
          </p>
        </div>
        <figure className="mt-8">
          <Picture
            src="/assets/competition-2026/volunteers.jpg"
            alt="A group of volunteers standing together at the 2026 Verboheit awards ceremony"
            width="1600"
            height="601"
            sizes="(min-width: 86rem) 80rem, 100vw"
            loading="lazy"
            decoding="async"
            className="aspect-[8/3] w-full object-cover object-center"
          />
        </figure>
        {volunteerQuotes.length > 0 && (
          <div className="mt-10 grid gap-8 md:grid-cols-2">
            {volunteerQuotes.map(({ name, quote }) => (
              <figure key={name + quote} className="max-w-prose border-l-2 border-brand-cyan pl-5 only:col-span-full only:mx-auto">
                <blockquote className="font-serif text-2xl leading-snug text-brand-blue lg:text-3xl">
                  “{quote}”
                </blockquote>
                <figcaption className="mt-4 font-semibold">{name}</figcaption>
              </figure>
            ))}
          </div>
        )}
      </section>
      {showVolunteers && volunteerProfiles.length > 0 && <VolunteerProfiles />}
      <section id="join" className="site-width grid scroll-mt-20 gap-8 border-t border-brand-blue/20 py-12 lg:grid-cols-[1fr_1.15fr] lg:gap-16 lg:py-16">
        <div>
          <h2 className="section-heading">How to join</h2>
          <p className="mt-4 max-w-[44ch] text-lg leading-relaxed text-slate-700">
            We’re welcoming volunteers for the fourth edition. Simply introduce yourself
            and tell us a little about what you’d like to contribute.
          </p>
          <p className="mt-4 max-w-[44ch] text-lg leading-relaxed text-slate-700">
            If you already know someone on the team, you can reach out to them directly.
          </p>
          <Button href={formUrl || `mailto:${email}?subject=${encodeURIComponent(subject)}`} className="mt-6 gap-4" onClick={() => posthog.capture('volunteer_interest_clicked', { method: formUrl ? 'form' : 'email' })}>
            {formUrl ? 'Express interest' : 'Email the team'} <ArrowUpRight aria-hidden="true" size={18} />
          </Button>
          <p className="mt-3 break-all text-slate-600">{email}</p>
        </div>
        <div>
          <h3 className="text-xl font-semibold">What happens next?</h3>
          <p className="mt-3 max-w-prose text-lg leading-relaxed text-slate-700">
            Our project coordinator will get in touch for a brief chat, introduce you to
            the team and add you to our group chat.
          </p>
          <p className="mt-4 max-w-prose text-lg leading-relaxed text-slate-700">
            We meet regularly online to plan and organise the competition. As you settle in,
            you’ll get to know other volunteers and find where you can contribute best.
          </p>
        </div>
      </section>
    </>
  );
}

function VolunteerProfiles() {
  return (
    <section className="site-width border-t border-brand-blue/20 py-12 lg:py-16">
      <h2 className="section-heading">Meet our volunteers</h2>
      <p className="mt-4 text-lg text-slate-700">Meet some of the people who make the competition possible.</p>
      <ul className="mt-8 flex flex-wrap justify-center gap-x-5 gap-y-9 sm:gap-x-8">
        {volunteerProfiles.map(({ name, photo, linkedIn }) => (
          <li key={linkedIn || name} className="flex w-32 flex-col items-center text-center wrap-break-word sm:w-40">
            {photo ? (
              <img src={photo} loading="lazy" alt="" className="aspect-square w-28 max-w-full rounded-full object-cover sm:w-32" />
            ) : (
              <div aria-hidden="true" className="grid aspect-square w-28 max-w-full place-items-center rounded-full bg-brand-light font-serif text-4xl text-brand-blue sm:w-32">
                {name.trim().split(/\s+/).slice(0, 2).map(part => part[0]).join('')}
              </div>
            )}
            <h3 className="mt-4 text-lg font-semibold">{name}</h3>
            {linkedIn && (
              <a className="editorial-link mt-2 text-sm" href={linkedIn} aria-label={`${name} on LinkedIn`}>
                LinkedIn <ArrowUpRight size={15} aria-hidden="true" />
              </a>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
