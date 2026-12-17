import React from 'react';
import { Link } from 'react-router-dom';
import { Plus } from 'lucide-react';
import { eligibleLocations, stages } from '../competition';

export const faqs = [
  {
    question: 'Who can participate in the competition?',
    answer:
      `The competition is open to students in SS1, SS2 and SS3 attending schools in ${eligibleLocations}. We use the school’s address to determine eligibility, even if the student lives in another state.`,
  },
  {
    question: 'How do I register?',
    answer: (
      <span>
        Registration opens on 4 January 2027.{' '}
        <Link
          to="/waitlist"
          className="font-semibold text-brand-blue underline underline-offset-4 hover:text-brand-purple"
        >
          Join the waitlist for a reminder
        </Link>
        .
      </span>
    ),
  },
  {
    question: 'What happens after registration?',
    answer:
      'You will be notified that your registration is successful. After registration fully closes, you will be invited to a virtual information session on the competition.',
  },
  {
    question: 'Is there a registration fee?',
    answer: 'No. Entry is free.',
  },
  {
    question: 'Can my child take the tests on a smartphone?',
    answer:
      'Yes. Students can use a smartphone or computer for the screening test and weekly quizzes. They need an internet connection and must allow access to the phone’s camera or the computer’s webcam during the tests.',
  },
  {
    question: 'How does the competition work, and which stages are online?',
    answer: (
      <ol className="list-decimal space-y-4 pl-5">
        {stages.map(({ title, description }) => (
          <li key={title}>
            <strong className="text-ink">{title}</strong>
            <p>{description}</p>
          </li>
        ))}
      </ol>
    ),
  },
  {
    question: 'What should students study?',
    answer:
      'The questions follow the senior secondary school mathematics curriculum and draw on past WAEC, JAMB and SAT questions.',
  },
  {
    question: 'Will there be prizes or certificates?',
    answer: (
      <div className="space-y-4">
        <p>Students who complete the six-week league receive a certificate and a small prize.</p>
        <p>The top three students in the final win cash prizes.</p>
        <ul className="list-disc pl-5 space-y-2">
          <li>First place — ₦250,000</li>
          <li>Second place — ₦150,000</li>
          <li>Third place — ₦100,000</li>
        </ul>
        <p>
          The highest-ranked public school student outside the top three receives the{' '}
          <strong>Dipo Olomofe Prize</strong> of ₦100,000.
        </p>
      </div>
    ),
  },
  {
    question: 'Who can I contact if I have more questions?',
    answer: 'For additional questions, you can send us a message on Facebook, Instagram, WhatsApp or e-mail. Find the details down the page.',
  },
];

export function FAQSection({ heading: Heading = 'h1' }: { heading?: 'h1' | 'h2' }) {
  return (
    <section id="faqs" className="site-width scroll-mt-20 py-12 lg:py-20">
      <div className="grid gap-7 lg:grid-cols-[1fr_1.15fr] lg:gap-16">
        <div>
          <Heading className="section-heading">Frequently asked questions</Heading>
          <p className="mt-4 max-w-[40ch] text-lg leading-relaxed text-slate-700">
            Find answers about eligibility, the competition and what to expect.
          </p>
        </div>
        <FAQList />
      </div>
    </section>
  );
}

export default function FAQList() {
  return (
    <div className="border-y border-brand-blue/20">
      {faqs.map(({ question, answer }) => (
        <details key={question} className="group border-b border-brand-blue/20 last:border-b-0">
          <summary className="flex min-h-16 cursor-pointer list-none items-center justify-between gap-5 py-5 text-lg font-semibold text-ink marker:content-none focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-brand-blue [&::-webkit-details-marker]:hidden">
            {question}
            <Plus size={20} aria-hidden="true" className="shrink-0 text-brand-blue transition-transform group-open:rotate-45" />
          </summary>
          <div className="max-w-prose pb-6 leading-relaxed text-slate-700">{answer}</div>
        </details>
      ))}
    </div>
  );
}
