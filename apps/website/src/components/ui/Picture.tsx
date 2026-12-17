import React from 'react';

interface PictureProps extends Omit<React.ImgHTMLAttributes<HTMLImageElement>, 'srcSet'> {
  src: string;
  widths?: number[];
}

const defaultWidths = [480, 800, 1200, 1600];

export default function Picture({
  src,
  widths = defaultWidths,
  alt = '',
  sizes,
  ...imgProps
}: PictureProps) {
  const base = src.replace(/\.[^./]+$/, '');
  const srcSet = widths.map((width) => `${base}-${width}.webp ${width}w`).join(', ');

  return (
    <picture className="contents">
      <source type="image/webp" srcSet={srcSet} sizes={sizes} />
      <img src={src} alt={alt} sizes={sizes} {...imgProps} />
    </picture>
  );
}
