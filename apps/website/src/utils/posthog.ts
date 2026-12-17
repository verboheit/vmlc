import posthog from "posthog-js";
import { env } from "../env";

// Initialises PostHog once, in the browser only. The route modules are also
// executed in Node when pages are prerendered at build time, so skip there.
// Other modules reach the same client with: import posthog from 'posthog-js'
// (or `import { posthog } from '../utils/posthog'`).
if (typeof window !== "undefined") {
  if (env.posthogToken && env.posthogHost) {
    posthog.init(env.posthogToken, {
      api_host: env.posthogHost,
      defaults: "2025-05-24",
      // Uncaught errors and unhandled promise rejections
      capture_exceptions: true,
      // Structured logs sent only through posthog.logger (console autocapture stays off)
      logs: {
        serviceName: "vmlc-website",
        environment: import.meta.env.MODE,
      },
    });
  } else {
    const missing = !env.posthogToken
      ? "VITE_PUBLIC_POSTHOG_PROJECT_TOKEN"
      : "VITE_PUBLIC_POSTHOG_HOST";
    if (import.meta.env.DEV) {
      throw new Error(
        `${missing} variable required by PostHog is missing or un-configured, this causes events to be silently missed. This error stops appearing once ${missing} is configured`,
      );
    }
  }
}

export { posthog };
