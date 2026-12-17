import { env } from '../env';
import React, { useEffect, useRef, useState, type FormEvent } from 'react';
import { CalendarDays, Check } from 'lucide-react';
import { Link } from 'react-router-dom';
import Button from '../components/ui/Button';
import HeroBackground from '../components/HeroBackground';
import type { components } from '../generated/api';
import { usePageMeta } from '../utils/seo';
import { posthog } from '../utils/posthog';

type Signup = components['schemas']['WaitlistSignup'];
type Countries = components['schemas']['Countries'];
type Message = components['schemas']['Message'];

const inputClass =
  'w-full min-w-0 rounded border border-slate-400 bg-white px-3 py-3 text-base focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue';

const regionNames = new Intl.DisplayNames(['en'], { type: 'region' });
const apiUrl = env.apiUrl;

export default function Waitlist() {
  usePageMeta({
    title: 'Join the waitlist | Verboheit Mathematics League Competition',
    description: 'Get email updates about registration for the Verboheit Mathematics League Competition, opening on 4 January 2027.',
  });

  const [countries, setCountries] = useState<Countries>({ NG: 234 });
  const [countriesUnavailable, setCountriesUnavailable] = useState(false);
  const [country, setCountry] = useState('NG');
  const [pending, setPending] = useState(false);
  const [joined, setJoined] = useState(false);
  const [error, setError] = useState('');
  const successHeading = useRef<HTMLHeadingElement>(null);

  useEffect(() => {
    const controller = new AbortController();
    fetch(`${apiUrl}/api/waitlist/countries`, { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error('Country list unavailable');
        setCountries(await response.json());
        setCountriesUnavailable(false);
      })
      .catch(() => {
        if (!controller.signal.aborted) setCountriesUnavailable(true);
      });
    return () => controller.abort();
  }, []);

  useEffect(() => {
    if (joined) successHeading.current?.focus();
  }, [joined]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    setPending(true);
    setError('');
    try {
      const response = await fetch(`${apiUrl}/api/waitlist`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-VMLC-CSRF': '1' },
        body: JSON.stringify({
          fullName: form.get('fullName') as Signup['fullName'],
          email: form.get('email') as Signup['email'],
          role: form.get('role') as Signup['role'],
          phone: form.get('phone') as Signup['phone'],
          country,
        } satisfies Signup),
      });
      if (response.ok) {
        posthog.capture('waitlist_signup_submitted', {
          role: form.get('role'),
          country,
          has_phone: Boolean(form.get('phone')),
        });
        posthog.logger.info('waitlist signup accepted', { status: response.status });
        setJoined(true);
      } else {
        posthog.capture('waitlist_signup_failed', { reason: 'api_error', status: response.status });
        posthog.logger.error('waitlist signup rejected by API', { status: response.status });
        const data: Message | null = await response.json().catch(() => null);
        setError(data?.message || 'We couldn’t complete your request. Please try again.');
      }
    } catch {
      posthog.capture('waitlist_signup_failed', { reason: 'network_error' });
      posthog.logger.warn('waitlist signup request failed to reach API');
      setError('We couldn’t connect. Check your connection and try again.');
    } finally {
      setPending(false);
    }
  }

  const regions = Object.keys(countries)
    .map((code) => ({ code, name: regionNames.of(code) ?? code }))
    .sort((a, b) => a.name.localeCompare(b.name));

  return (
    <section className="relative overflow-hidden bg-brand-navy px-5 py-12 sm:py-20">
      <HeroBackground />
      <div className="site-width relative grid items-start gap-10 lg:grid-cols-[1fr_0.9fr] lg:gap-16">
        <div className="text-white lg:sticky lg:top-28 lg:py-8">
          <p className="mb-3 text-sm font-semibold text-brand-accent sm:mb-4 sm:text-base">
            Verboheit Mathematics League Competition
          </p>
          <h1 className="text-balance font-serif text-[clamp(2.75rem,6vw,4.5rem)] leading-[1.04] tracking-tight">
            Join the waitlist
          </h1>
          <p className="mt-4 max-w-[32ch] text-pretty text-base leading-relaxed text-brand-accent sm:mt-5 sm:text-lg">
            We’ll send you updates by email. You’ll still need to register when entries open.
          </p>
          <p className="mt-6 flex items-center gap-3 border-t border-white/25 pt-4 text-sm text-brand-accent sm:mt-8 sm:pt-5 sm:text-base">
            <CalendarDays size={20} className="shrink-0" aria-hidden="true" />
            <span>Registration opens on <time dateTime="2027-01-04" className="font-semibold whitespace-nowrap text-white">4 January 2027</time></span>
          </p>
        </div>

        <div className="rounded bg-white p-5 text-ink sm:p-8 lg:p-10">
          {joined ? (
            <div className="space-y-4 py-5">
              <Check size={32} className="text-brand-blue" aria-hidden="true" />
              <h2 ref={successHeading} tabIndex={-1} className="font-serif text-3xl font-bold">
                You’re on the waitlist
              </h2>
              <p className="leading-relaxed text-slate-700">Thanks for joining. We’ll email you updates about registration, which opens on 4 January 2027.</p>
              <Link to="/" className="inline-block font-semibold text-brand-blue underline">Back to home</Link>
            </div>
          ) : (
            <form onSubmit={submit} className="space-y-5">
              <div>
                <h2 className="font-serif text-3xl leading-tight text-brand-blue">Stay informed</h2>
                <p className="mt-2 text-sm leading-relaxed text-slate-600">Leave your details and we’ll keep you updated by email.</p>
              </div>
              <div>
                <label htmlFor="fullName" className="mb-2 block font-semibold">Full name</label>
                <input id="fullName" name="fullName" type="text" autoComplete="name" required className={inputClass} />
              </div>

              <div>
                <label htmlFor="email" className="mb-2 block font-semibold">Email address</label>
                <input id="email" name="email" type="email" autoComplete="email" maxLength={254} required className={inputClass} />
              </div>

              <fieldset>
                <legend className="mb-2 font-semibold">I’m joining as</legend>
                <div className="grid gap-2 sm:grid-cols-2">
                  <label className="flex items-center gap-2 rounded border border-slate-400 px-3 py-3">
                    <input type="radio" name="role" value="student" required className="accent-brand-blue" />
                    a student
                  </label>
                  <label className="flex items-center gap-2 rounded border border-slate-400 px-3 py-3">
                    <input type="radio" name="role" value="parent_guardian" className="accent-brand-blue" />
                    a parent or guardian
                  </label>
                </div>
              </fieldset>

              <details className="group border-y border-brand-blue/20 py-4">
                <summary className="flex cursor-pointer list-none items-center justify-between gap-3 font-semibold text-brand-blue marker:content-none focus-visible:outline-2 focus-visible:outline-brand-blue [&::-webkit-details-marker]:hidden">
                  Add a phone number <span className="text-sm font-normal text-slate-600">Optional <span aria-hidden="true" className="inline-block transition-transform group-open:rotate-45">+</span></span>
                </summary>
                <div className="mt-4">
                <label htmlFor="phone" className="mb-2 block font-semibold">
                  Phone number <span className="font-normal text-slate-600">(optional)</span>
                </label>
                <div className="grid gap-2 sm:grid-cols-2">
                  <select aria-label="Country calling code" value={country} onChange={(event) => setCountry(event.target.value)} className={inputClass}>
                    {regions.map(({ code, name }) => (
                      <option key={code} value={code}>{name} (+{countries[code]})</option>
                    ))}
                  </select>
                  <input id="phone" name="phone" type="tel" autoComplete="tel-national" placeholder={country === 'NG' ? '0801 234 5678' : undefined} maxLength={40} className={inputClass} />
                </div>
                {countriesUnavailable && (
                  <p className="mt-2 text-sm text-slate-600">Only Nigeria is available right now. You can leave the phone number blank and join by email.</p>
                )}
                </div>
              </details>

              {error && <p role="alert" className="rounded bg-red-50 p-3 text-red-800">{error} If the problem continues, email <a className="underline" href={`mailto:${env.email}`}>{env.email}</a>.</p>}
              <Button type="submit" fullWidth disabled={pending}>{pending ? 'Joining…' : 'Join the waitlist'}</Button>
              <p className="text-sm text-slate-600">
                By joining, you agree to receive competition registration updates by email. Read our{' '}
                <Link to="/privacy-policy" className="text-brand-blue underline">privacy policy</Link>.
              </p>
            </form>
          )}
        </div>
      </div>
    </section>
  );
}
