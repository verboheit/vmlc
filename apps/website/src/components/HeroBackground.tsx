import React from 'react';
import Picture from './ui/Picture';

export default function HeroBackground() {
  return (
    <div aria-hidden="true" className="absolute inset-0">
      {/* Waitlist backdrop: silhouetted students watching a quiz screen, with quiet space behind the copy on the left and the form on the right. */}
      <Picture
        src="/assets/2026/waitlist.jpg"
        alt=""
        width="1600"
        height="1280"
        sizes="100vw"
        fetchPriority="high"
        className="h-full w-full object-cover object-[50%_45%] opacity-45"
      />
      <div className="absolute inset-0 bg-gradient-to-r from-brand-navy/90 via-brand-navy/65 to-brand-navy/20" />
    </div>
  );
}
