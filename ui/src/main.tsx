import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App";

// Inject traceparent header into fetch requests when provided by optional
// OpenTelemetry JS instrumentation. Call `window.setTraceparent(tp)` with a
// W3C `traceparent` string to enable header propagation.
declare global {
  interface Window {
    __switchlist_traceparent?: string;
    setTraceparent?: (tp?: string) => void;
  }
}

// Expose setter so instrumentation can call `window.setTraceparent(tp)`.
window.setTraceparent = (tp?: string) => {
  if (tp) {
    window.__switchlist_traceparent = tp;
  } else {
    delete window.__switchlist_traceparent;
  }
};

// Wrap fetch to include traceparent header when set. This is a small,
// opt-in approach that doesn't force @opentelemetry dependencies in the UI.
if (typeof window !== "undefined" && typeof window.fetch === "function") {
  const originalFetch = window.fetch.bind(window) as (input: RequestInfo | URL, init?: RequestInit | undefined) => Promise<Response>;
  window.fetch = (input: RequestInfo | URL, init?: RequestInit | undefined) => {
    try {
      const tp = window.__switchlist_traceparent;
      if (tp) {
        const headers = new Headers(init && init.headers ? init.headers : undefined);
        if (!headers.has("traceparent")) {
          headers.set("traceparent", tp);
        }
        const newInit = Object.assign({}, init, { headers });
        return originalFetch(input, newInit);
      }
    } catch (e) {
      // swallow errors and fallback to original fetch
    }
    return originalFetch(input, init);
  };
}

ReactDOM.createRoot(document.getElementById("root") as HTMLElement).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
