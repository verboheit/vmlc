import React, { useEffect, useRef, useState } from 'react';
import { ChevronLeft, ChevronRight, Pause, Play } from 'lucide-react';
import Picture from './ui/Picture';

const slides = [
  { src: '/assets/2026/hero-09915.jpg', alt: 'A student receives a medal at the 2026 Verboheit awards', height: 1069 },
  { src: '/assets/2026/edition-2026.jpg', alt: 'A student receives a certificate with the team at the 2026 Verboheit awards', height: 1280 },
  { src: '/assets/2026/hero-09632.jpg', alt: 'A student poses with a certificate and two presenters at the 2026 Verboheit awards', height: 1280 },
  { src: '/assets/2026/hero-09698.jpg', alt: 'A student poses with an award and two presenters at the 2026 Verboheit awards', height: 1280 },
  { src: '/assets/2026/hero-09777.jpg', alt: 'A student receives an award with two presenters at the 2026 Verboheit awards', height: 1280 },
  { src: '/assets/2026/hero-00659.jpg', alt: 'Students hold prize cheques at the 2026 Verboheit awards', height: 1067 },
  { src: '/assets/2026/hero-00664.jpg', alt: 'Students pose with prize cheques on stage at the 2026 Verboheit awards', height: 1069 },
  { src: '/assets/hero.jpg', alt: 'Students and volunteers standing together at the 2026 Verboheit awards ceremony', height: 900 },
];

const controlClass = 'inline-flex min-h-11 min-w-11 items-center justify-center rounded-full bg-black/45 text-white hover:bg-black/70 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white';
const arrowClass = `${controlClass} absolute top-1/2 z-10 -translate-y-1/2 opacity-0 pointer-events-none transition-opacity motion-reduce:transition-none group-focus-within:pointer-events-auto group-focus-within:opacity-100 [@media(hover:hover)]:group-hover:pointer-events-auto [@media(hover:hover)]:group-hover:opacity-100`;
const overlayClass = 'transition-opacity motion-reduce:transition-none group-focus-within:opacity-100 [@media(hover:hover)]:group-hover:opacity-100';

export default function HeroSlideshow() {
  const [current, setCurrent] = useState(0);
  const [playing, setPlaying] = useState(false);
  const [hovered, setHovered] = useState(false);
  const [focused, setFocused] = useState(false);
  const [touchPaused, setTouchPaused] = useState(false);
  const touchStart = useRef<{ x: number; y: number } | null>(null);
  const resumeTimer = useRef<number | null>(null);

  useEffect(() => {
    const motion = window.matchMedia('(prefers-reduced-motion: reduce)');
    if (!motion.matches) setPlaying(true);
    const onMotionChange = (event: MediaQueryListEvent) => {
      if (event.matches) setPlaying(false);
    };
    motion.addEventListener('change', onMotionChange);
    return () => motion.removeEventListener('change', onMotionChange);
  }, []);

  useEffect(() => {
    if (!playing || hovered || focused || touchPaused) return;
    const timer = window.setInterval(() => setCurrent((index) => (index + 1) % slides.length), 6000);
    return () => window.clearInterval(timer);
  }, [playing, hovered, focused, touchPaused]);

  useEffect(() => () => {
    if (resumeTimer.current !== null) window.clearTimeout(resumeTimer.current);
  }, []);

  const move = (offset: number) => {
    setCurrent((index) => (index + offset + slides.length) % slides.length);
  };
  const onTouchStart = (event: React.TouchEvent<HTMLDivElement>) => {
    if (event.touches.length !== 1) {
      touchStart.current = null;
      return;
    }
    if (resumeTimer.current !== null) window.clearTimeout(resumeTimer.current);
    touchStart.current = { x: event.touches[0].clientX, y: event.touches[0].clientY };
    setTouchPaused(true);
  };
  const finishTouch = (event: React.TouchEvent<HTMLDivElement>, cancelled = false) => {
    const start = touchStart.current;
    const touch = event.changedTouches[0];
    if (!cancelled && start && touch) {
      const dx = touch.clientX - start.x;
      const dy = touch.clientY - start.y;
      if (Math.abs(dx) >= 45 && Math.abs(dx) > Math.abs(dy)) move(dx < 0 ? 1 : -1);
    }
    touchStart.current = null;
    if (resumeTimer.current !== null) window.clearTimeout(resumeTimer.current);
    resumeTimer.current = window.setTimeout(() => setTouchPaused(false), 5000);
  };
  const slide = slides[current];

  return (
    <div
      className="group relative min-w-0"
      role="group"
      aria-roledescription="carousel"
      aria-label="2026 awards photographs"
      onPointerEnter={(event) => { if (event.pointerType === 'mouse') setHovered(true); }}
      onPointerLeave={(event) => { if (event.pointerType === 'mouse') setHovered(false); }}
      onFocusCapture={() => setFocused(true)}
      onBlurCapture={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget)) setFocused(false);
      }}
    >
      <div
        className="touch-pan-y"
        onTouchStart={onTouchStart}
        onTouchEnd={(event) => finishTouch(event)}
        onTouchCancel={(event) => finishTouch(event, true)}
      >
        <figure>
          <Picture
            src={slide.src}
            alt={slide.alt}
            width="1600"
            height={slide.height}
            sizes="(min-width: 768px) 50vw, 100vw"
            className="aspect-[16/9] w-full select-none object-cover object-center"
            fetchPriority={current === 0 ? 'high' : 'auto'}
            draggable={false}
          />
          <figcaption className="sr-only">Photographs from the 2026 Verboheit awards ceremony. Swipe to change photographs.</figcaption>
        </figure>
      </div>
      <button type="button" className={`${arrowClass} left-3`} onClick={() => move(-1)} aria-label="Previous photograph">
        <ChevronLeft size={20} aria-hidden="true" />
      </button>
      <button type="button" className={`${arrowClass} right-3`} onClick={() => move(1)} aria-label="Next photograph">
        <ChevronRight size={20} aria-hidden="true" />
      </button>
      <button type="button" className={`${controlClass} ${overlayClass} absolute bottom-3 right-3 z-10 group-focus-within:pointer-events-auto [@media(hover:hover)]:group-hover:pointer-events-auto ${touchPaused ? 'pointer-events-auto opacity-100' : 'pointer-events-none opacity-0'}`} onClick={() => setPlaying((value) => !value)} aria-label={playing ? 'Pause slideshow' : 'Play slideshow'}>
        {playing ? <Pause size={18} aria-hidden="true" /> : <Play size={18} aria-hidden="true" />}
      </button>
      <div aria-hidden="true" className={`${overlayClass} pointer-events-none absolute bottom-4 left-3 flex gap-1.5 rounded-full bg-black/45 px-3 py-2 ${touchPaused ? 'opacity-100' : 'opacity-0'}`}>
        {slides.map((item, index) => (
          <span key={item.src} className={`h-2 w-2 rounded-full ${index === current ? 'bg-white' : 'bg-white/45'}`} />
        ))}
      </div>
      <span className="sr-only" aria-live={playing && !hovered && !focused && !touchPaused ? 'off' : 'polite'}>
        {current + 1} / {slides.length}
      </span>
    </div>
  );
}
