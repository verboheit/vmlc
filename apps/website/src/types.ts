import React from 'react';

// Props interfaces define what arguments a React Component accepts.
export type ButtonProps = {
  variant?: 'primary' | 'outline' | 'white' | 'ghost';
  fullWidth?: boolean;
} & (
  | (React.ButtonHTMLAttributes<HTMLButtonElement> & { to?: never; href?: never })
  | (React.AnchorHTMLAttributes<HTMLAnchorElement> & { to: string; href?: never })
  | (React.AnchorHTMLAttributes<HTMLAnchorElement> & { href: string; to?: never })
);
