import React from 'react';
import { Link } from 'react-router-dom';
import { ButtonProps } from '../../types';

const baseStyles =
  'inline-flex items-center justify-center rounded px-6 py-3 font-semibold transition-colors duration-200 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue';

const variants = {
  primary: 'bg-brand-blue text-white hover:bg-brand-navy',
  outline: 'border-2 border-white text-white hover:bg-white/10 focus-visible:outline-white',
  white: 'bg-white text-brand-blue hover:bg-brand-light focus-visible:outline-white',
  ghost: 'text-brand-blue hover:bg-brand-light',
};

const Button: React.FC<ButtonProps> = ({
  children,
  variant = 'primary',
  fullWidth = false,
  className = '',
  ...props
}) => {
  const disabled = 'disabled' in props && props.disabled;
  const combinedClassName = `${baseStyles} ${variants[variant]} ${fullWidth ? 'w-full' : ''} ${disabled ? 'opacity-50 cursor-not-allowed' : ''} ${className}`;

  if ('to' in props && props.to !== undefined) {
    const { to, ...linkProps } = props as { to: string } & Omit<
      React.AnchorHTMLAttributes<HTMLAnchorElement>,
      'to'
    >;
    return (
      <Link {...linkProps} to={to} className={combinedClassName}>
        {children}
      </Link>
    );
  }
  if ('href' in props && props.href !== undefined) {
    const { href, ...anchorProps } = props as { href: string } & Omit<
      React.AnchorHTMLAttributes<HTMLAnchorElement>,
      'href'
    >;
    return (
      <a {...anchorProps} href={href} className={combinedClassName}>
        {children}
      </a>
    );
  }
  return (
    <button {...(props as React.ButtonHTMLAttributes<HTMLButtonElement>)} className={combinedClassName}>
      {children}
    </button>
  );
};

export default Button;
