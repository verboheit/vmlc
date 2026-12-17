import React, { useEffect, useRef, useState } from 'react';
import { Menu, X } from 'lucide-react';
import { Link, useLocation } from 'react-router-dom';
import Button from './ui/Button';
import Logo from './Logo';

const navigation = [
  { to: '/#about', label: 'Our story' },
  { to: '/#stages', label: 'Stages' },
  { to: '/volunteers', label: 'Volunteers' },
  { to: '/#faqs', label: 'FAQs' },
  { to: '/support-us', label: 'Support us' },
];

export default function Header() {
  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const location = useLocation();
  const menuButtonRef = useRef<HTMLButtonElement>(null);

  useEffect(() => setIsMenuOpen(false), [location]);

  useEffect(() => {
    if (!isMenuOpen) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setIsMenuOpen(false);
        menuButtonRef.current?.focus();
      }
    };
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('keydown', onKeyDown);
      document.body.style.overflow = previousOverflow;
    };
  }, [isMenuOpen]);

  return (
    <header className="sticky top-0 z-50 border-b border-slate-200 bg-white">
      <div className="site-width flex h-20 items-center justify-between gap-5">
        <Link to="/" aria-label="Verboheit home" onClick={() => setIsMenuOpen(false)}>
          <Logo />
        </Link>
        <nav aria-label="Main navigation" className="hidden items-center gap-5 lg:flex xl:gap-8">
          {navigation.map(({ to, label }) => (
            <Link
              key={to}
              to={to}
              aria-current={location.pathname === to ? 'page' : undefined}
              className="text-sm font-medium text-ink hover:text-brand-blue focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-brand-blue aria-[current=page]:text-brand-blue xl:text-base"
            >
              {label}
            </Link>
          ))}
          <Button to="/waitlist" variant="primary" className="px-4 py-2 text-sm xl:px-5 xl:text-base">
            Join the waitlist
          </Button>
        </nav>
        <button
          ref={menuButtonRef}
          type="button"
          onClick={() => setIsMenuOpen(open => !open)}
          aria-label={isMenuOpen ? 'Close menu' : 'Open menu'}
          aria-expanded={isMenuOpen}
          aria-controls="mobile-navigation"
          className="flex size-11 items-center justify-center text-brand-blue focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue lg:hidden"
        >
          {isMenuOpen ? <X aria-hidden="true" size={24} /> : <Menu aria-hidden="true" size={24} />}
        </button>
      </div>
      {isMenuOpen && (
        <nav id="mobile-navigation" aria-label="Mobile navigation" className="absolute inset-x-0 max-h-[calc(100dvh-5rem)] overflow-y-auto border-t border-slate-200 bg-white shadow-lg lg:hidden">
          <div className="site-width py-4">
            {navigation.map(({ to, label }) => (
              <Link key={to} to={to} onClick={() => setIsMenuOpen(false)} className="block border-b border-slate-200 py-3 font-medium text-ink hover:text-brand-blue focus-visible:outline-2 focus-visible:outline-brand-blue">
                {label}
              </Link>
            ))}
            <Button to="/waitlist" variant="primary" fullWidth className="mt-5" onClick={() => setIsMenuOpen(false)}>
              Join the waitlist
            </Button>
          </div>
        </nav>
      )}
    </header>
  );
}
