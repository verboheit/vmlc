// Vite exposes these settings to the browser at build time. Do not put secrets here.
export const env = {
  email: import.meta.env.VITE_EMAIL || 'hello@verboheit.org',
  phone: import.meta.env.VITE_PHONE || '',
  apiUrl: (import.meta.env.VITE_API_URL || '').replace(/\/$/, ''),
  waitlistApiUrl: (import.meta.env.VITE_WAITLIST_API_URL || '').trim().replace(/\/+$/, ''),
  volunteerFormUrl: import.meta.env.VITE_VOLUNTEER_FORM_URL?.trim(),
  showVolunteers: import.meta.env.VITE_SHOW_VOLUNTEERS === 'true',
};
