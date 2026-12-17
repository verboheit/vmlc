/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_EMAIL?: string;
  readonly VITE_VOLUNTEER_FORM_URL?: string;
  readonly VITE_SHOW_VOLUNTEERS?: string;
  readonly VITE_PHONE?: string;
  readonly VITE_API_URL?: string;
  readonly VITE_PUBLIC_POSTHOG_PROJECT_TOKEN?: string;
  readonly VITE_PUBLIC_POSTHOG_HOST?: string;
}
