import React from 'react';
import { ArrowRight } from 'lucide-react';
import Hero from '../components/Hero';
import Button from '../components/ui/Button';
import { eligibleLocations } from '../competition';
import PastEditions from '../components/PastEdition';
import About from '../components/About';
import Stages from '../components/Stages';
import Partners from '../components/Partners';
import FAQList from '../components/FAQList';
import { usePageMeta } from '../utils/seo';

const quickLink =
  'flex min-h-12 items-center justify-between gap-4 border-b border-brand-blue/20 py-3 font-semibold text-brand-blue underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2';

export default function Home() {
  usePageMeta({
    title: 'Verboheit Mathematics League Competition',
    description: 'An annual mathematics competition for senior secondary school students in Nigeria. Free to enter.',
  });

  return (
    <>
      <Hero />
      <section className="bg-brand-light">
        <div className="site-width grid items-center gap-6 py-9 md:grid-cols-[1.4fr_1fr] md:gap-12 lg:py-12">
          <div>
            <h2 className="section-heading">Who can participate?</h2>
            <p className="mt-3 max-w-[52ch] text-pretty text-lg leading-relaxed text-slate-700">
              Open to students in <strong>SS1, SS2 and SS3</strong> attending schools in {eligibleLocations}.
            </p>
          </div>
          <nav aria-label="Competition information" className="border-t border-brand-blue/20">
            <a href="#stages" className={quickLink}>
              See the competition stages <ArrowRight size={18} aria-hidden="true" />
            </a>
            <a href="#past-edition" className={quickLink}>
              Previous editions <ArrowRight size={18} aria-hidden="true" />
            </a>
            <a href="#faqs" className={quickLink}>
              Frequently asked questions <ArrowRight size={18} aria-hidden="true" />
            </a>
          </nav>
        </div>
      </section>
      <Stages />
      <About />
      <PastEditions />
      <section className="bg-brand-blue text-white">
        <div className="site-width flex flex-wrap items-center justify-between gap-6 py-10 lg:py-14">
          <div>
            <h2 className="section-heading text-white">Get a registration reminder</h2>
            <p className="mt-3 max-w-prose text-pretty leading-relaxed">
              Registration opens on <time dateTime="2027-01-04">4 January 2027</time>. Join the waitlist to stay updated.
            </p>
          </div>
          <Button to="/waitlist" variant="white" className="gap-6">
            Join the waitlist <ArrowRight size={19} aria-hidden="true" />
          </Button>
        </div>
      </section>
      <section id="faqs" className="site-width scroll-mt-20 py-12 lg:py-20">
        <div className="grid gap-7 lg:grid-cols-[1fr_1.15fr] lg:gap-16">
          <div>
            <h2 className="section-heading">Frequently asked questions</h2>
            <p className="mt-4 max-w-[40ch] text-lg leading-relaxed text-slate-700">
              Find answers about eligibility, the competition and what to expect.
            </p>
          </div>
          <FAQList />
        </div>
      </section>
      <Partners />
    </>
  );
}
