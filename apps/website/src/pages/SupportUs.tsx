import { env } from '../env';
import React, { useEffect, useRef, useState } from 'react';
import { ArrowUpRight, Check } from 'lucide-react';
import { Link } from 'react-router-dom';
import Button from '../components/ui/Button';
import Picture from '../components/ui/Picture';
import { validateEmail, validatePhone } from '../utils/validation';
import { extractErrorMessage, handleNetworkError } from '../utils/api';
import { usePageMeta } from '../utils/seo';

type SupportType = 'sponsorship' | 'partnership' | 'media_publiciy' | 'other';

interface SupportFormData {
  full_name: string;
  email: string;
  organization: string;
  type: SupportType;
  phone: string;
  message: string;
  consent: boolean;
}

const baseApiUrl = env.apiUrl;
const contactEmail = env.email;
const packUrl = `mailto:${contactEmail}?subject=${encodeURIComponent('Verboheit sponsorship pack request')}`;

const inputClass =
  'w-full min-w-0 rounded border border-slate-400 bg-white px-3 py-3 text-base focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue';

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

const supportOptions: { value: SupportType; label: string }[] = [
  { value: 'sponsorship', label: 'Sponsorship' },
  { value: 'partnership', label: 'Partnership' },
  { value: 'media_publiciy', label: 'Media / Publicity' },
  { value: 'other', label: 'Other' },
];

export default function SupportUs() {
  usePageMeta({
    title: 'Support the competition | Verboheit Mathematics League Competition',
    description: 'Sponsor, partner with or help publicise the Verboheit Mathematics League Competition to keep it free for students.',
  });

  const [formData, setFormData] = useState<SupportFormData>({
    full_name: '',
    email: '',
    organization: '',
    type: 'sponsorship',
    phone: '',
    message: '',
    consent: false,
  });
  const [status, setStatus] = useState<'idle' | 'loading' | 'success' | 'error'>('idle');
  const [message, setMessage] = useState('');
  const [honeypot, setHoneypot] = useState('');
  const successHeading = useRef<HTMLHeadingElement>(null);

  useEffect(() => {
    if (status === 'success') successHeading.current?.focus();
  }, [status]);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>) => {
    const { name, value, type } = e.target;
    const val = type === 'checkbox' ? (e.target as HTMLInputElement).checked : value;
    setFormData((prev) => ({ ...prev, [name]: val }));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setStatus('loading');
    setMessage('');

    const phone = formData.phone.replace(/[\s-]/g, '');

    // Honeypot field: silently accept submissions from bots that fill it in.
    if (honeypot) {
      setStatus('success');
      setMessage('Thank you for your support inquiry. Our team will reach out to you shortly.');
      setHoneypot('');
      return;
    }

    if (!validateEmail(formData.email)) {
      setStatus('error');
      setMessage('Please enter a valid email address.');
      return;
    }

    if (phone && !validatePhone(phone)) {
      setStatus('error');
      setMessage('Please enter a valid Nigerian phone number, such as 0801 234 5678 or +234 801 234 5678.');
      return;
    }

    try {
      const response = await fetch(`${baseApiUrl}/v1/support-us/`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ ...formData, phone }),
      });

      if (response.ok) {
        setStatus('success');
        setMessage('Thank you for your support inquiry. Our team will reach out to you shortly. A confirmation email has been sent to your inbox.');
        setFormData({
          full_name: '',
          email: '',
          organization: '',
          type: 'sponsorship',
          phone: '',
          message: '',
          consent: false,
        });
      } else {
        const errorData = await response.json().catch(() => ({}));
        setStatus('error');
        setMessage(extractErrorMessage(errorData));
      }
    } catch {
      setStatus('error');
      setMessage(handleNetworkError());
    }
  };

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
          <Button href="#inquiry" className="mt-6 gap-3">
            Start a conversation <ArrowUpRight size={18} aria-hidden="true" />
          </Button>
          <div className="mt-5">
            <a className="editorial-link" href={packUrl}>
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
          {baseApiUrl && (
            <>
              <p className="mt-4 max-w-[44ch] text-lg leading-relaxed text-slate-700">
                Prefer email? Reach us directly at:
              </p>
              <a className="editorial-link mt-3 break-all" href={`mailto:${contactEmail}`}>
                {contactEmail} <ArrowUpRight size={16} aria-hidden="true" />
              </a>
            </>
          )}
        </div>

        <div>
          {!baseApiUrl ? (
            <div className="rounded bg-brand-light p-6 sm:p-8">
              <h3 className="font-serif text-2xl text-brand-blue">Contact the team</h3>
              <p className="mt-3 leading-relaxed text-slate-700">
                For sponsorship, partnership or media inquiries, send us an email and we will get
                back to you.
              </p>
              <Button href={`mailto:${contactEmail}`} className="mt-5 break-all">
                {contactEmail} <ArrowUpRight size={18} aria-hidden="true" />
              </Button>
            </div>
          ) : status === 'success' ? (
            <div className="space-y-4 rounded bg-brand-light p-6 sm:p-8">
              <Check size={32} className="text-brand-blue" aria-hidden="true" />
              <h3 ref={successHeading} tabIndex={-1} className="font-serif text-3xl font-bold text-ink">
                Message sent
              </h3>
              <p className="leading-relaxed text-slate-700">{message}</p>
              <Button type="button" onClick={() => setStatus('idle')}>
                Send another inquiry
              </Button>
            </div>
          ) : (
            <form onSubmit={handleSubmit} className="space-y-5">
              <div aria-hidden="true" className="absolute -left-[9999px] h-px w-px overflow-hidden">
                <label htmlFor="website">Website</label>
                <input
                  type="text"
                  id="website"
                  name="website"
                  tabIndex={-1}
                  autoComplete="off"
                  value={honeypot}
                  onChange={(e) => setHoneypot(e.target.value)}
                />
              </div>
              <div className="grid gap-5 sm:grid-cols-2">
                <div>
                  <label htmlFor="full_name" className="mb-2 block font-semibold">Full name</label>
                  <input
                    type="text"
                    id="full_name"
                    name="full_name"
                    autoComplete="name"
                    required
                    value={formData.full_name}
                    onChange={handleChange}
                    className={inputClass}
                  />
                </div>
                <div>
                  <label htmlFor="email" className="mb-2 block font-semibold">Email address</label>
                  <input
                    type="email"
                    id="email"
                    name="email"
                    autoComplete="email"
                    maxLength={254}
                    required
                    value={formData.email}
                    onChange={handleChange}
                    className={inputClass}
                  />
                </div>
              </div>

              <div className="grid gap-5 sm:grid-cols-2">
                <div>
                  <label htmlFor="organization" className="mb-2 block font-semibold">
                    Organisation <span className="font-normal text-slate-600">(optional)</span>
                  </label>
                  <input
                    type="text"
                    id="organization"
                    name="organization"
                    autoComplete="organization"
                    value={formData.organization}
                    onChange={handleChange}
                    className={inputClass}
                  />
                </div>
                <div>
                  <label htmlFor="phone" className="mb-2 block font-semibold">
                    Phone number <span className="font-normal text-slate-600">(optional)</span>
                  </label>
                  <input
                    type="tel"
                    id="phone"
                    name="phone"
                    autoComplete="tel"
                    maxLength={20}
                    value={formData.phone}
                    onChange={handleChange}
                    className={inputClass}
                    placeholder="0801 234 5678"
                  />
                </div>
              </div>

              <div>
                <label htmlFor="type" className="mb-2 block font-semibold">Support type</label>
                <select
                  id="type"
                  name="type"
                  value={formData.type}
                  onChange={handleChange}
                  className={inputClass}
                >
                  {supportOptions.map(({ value, label }) => (
                    <option key={value} value={value}>{label}</option>
                  ))}
                </select>
              </div>

              <div>
                <label htmlFor="message" className="mb-2 block font-semibold">Message</label>
                <textarea
                  id="message"
                  name="message"
                  required
                  rows={5}
                  value={formData.message}
                  onChange={handleChange}
                  className={inputClass}
                  placeholder="How would you like to support us?"
                ></textarea>
              </div>

              <div className="flex items-start gap-3 rounded bg-brand-light p-4">
                <input
                  type="checkbox"
                  id="consent"
                  name="consent"
                  checked={formData.consent}
                  onChange={handleChange}
                  className="mt-1 h-5 w-5 shrink-0 accent-brand-blue"
                />
                <label htmlFor="consent" className="text-sm leading-relaxed text-brand-blue">
                  I consent to be contacted by the Verboheit team regarding my support inquiry.
                  Read our{' '}
                  <Link to="/privacy-policy" className="underline">privacy policy</Link>.
                </label>
              </div>

              {status === 'error' && (
                <p role="alert" className="rounded bg-red-50 p-3 text-red-800">
                  {message} If the problem continues, email{' '}
                  <a className="underline" href={`mailto:${contactEmail}`}>{contactEmail}</a>.
                </p>
              )}

              <Button type="submit" fullWidth disabled={status === 'loading' || !formData.consent}>
                {status === 'loading' ? 'Sending…' : 'Send inquiry'}
              </Button>
            </form>
          )}
        </div>
      </section>
    </>
  );
}
