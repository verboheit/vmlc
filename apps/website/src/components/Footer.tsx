import React from 'react';
import { Facebook, Instagram, Linkedin } from 'lucide-react';
import { Link } from 'react-router-dom';
import { env } from '../env';

const footerLink = 'block w-fit py-1 text-brand-accent hover:text-white hover:underline underline-offset-4 focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-white';

export default function Footer() {
  const cleanPhone = env.phone.replace(/-/g, '');

  return (
    <footer id="footer" className="scroll-mt-20 bg-brand-navy pt-12 pb-6 text-white lg:pt-16">
      <div className="site-width">
        <div className="grid gap-10 sm:grid-cols-2 lg:grid-cols-[1.4fr_1fr_1fr_1.25fr]">
          <div>
            <h2 className="font-serif text-3xl leading-tight">Verboheit Mathematics League Competition</h2>
            <p className="mt-4 max-w-[28ch] leading-relaxed text-brand-accent">
              An initiative of Verboheit.
            </p>
          </div>
          <nav aria-label="Competition" className="space-y-1">
            <h3 className="mb-3 font-semibold">Competition</h3>
            <Link className={footerLink} to="/#stages">How it works</Link>
            <Link className={footerLink} to="/#past-edition">Previous editions</Link>
            <Link className={footerLink} to="/#faqs">FAQs</Link>
          </nav>
          <nav aria-label="Get involved" className="space-y-1">
            <h3 className="mb-3 font-semibold">Get involved</h3>
            <Link className={footerLink} to="/volunteers">Volunteer</Link>
            <Link className={footerLink} to="/support-us">Support us</Link>
            <Link className={footerLink} to="/waitlist">Join the waitlist</Link>
          </nav>
          <div>
            <h3 className="mb-3 font-semibold">Contact</h3>
            <a className={footerLink + ' break-all'} href={`mailto:${env.email}`}>{env.email}</a>
            {env.phone && <a className={footerLink} href={`https://wa.me/${cleanPhone}`}>{env.phone}</a>}
            <div className="mt-5 flex gap-3">
              <a href="https://www.linkedin.com/company/verboheit/" className="rounded border border-white/30 p-2.5 hover:bg-white/15 focus-visible:outline-2 focus-visible:outline-white" aria-label="LinkedIn"><Linkedin size={20} aria-hidden="true" /></a>
              <a href="https://www.instagram.com/verboheit_maths_competition/" className="rounded border border-white/30 p-2.5 hover:bg-white/15 focus-visible:outline-2 focus-visible:outline-white" aria-label="Instagram"><Instagram size={20} aria-hidden="true" /></a>
              <a href="https://www.facebook.com/p/Verboheit-Mathematics-League-Competition-61567079554764/" className="rounded border border-white/30 p-2.5 hover:bg-white/15 focus-visible:outline-2 focus-visible:outline-white" aria-label="Facebook"><Facebook size={20} aria-hidden="true" /></a>
            </div>
          </div>
        </div>
        <div className="mt-10 flex flex-wrap items-center justify-between gap-x-6 gap-y-3 border-t border-white/20 pt-6 text-sm text-brand-accent">
          <p>© {new Date().getFullYear()} Verboheit. All rights reserved.</p>
          <nav aria-label="Legal" className="flex flex-wrap gap-x-5">
            <Link className={footerLink} to="/privacy-policy">Privacy policy</Link>
            <Link className={footerLink} to="/terms-and-conditions">Terms and conditions</Link>
          </nav>
        </div>
      </div>
    </footer>
  );
}
