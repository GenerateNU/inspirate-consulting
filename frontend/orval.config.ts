import { defineConfig, type InputTransformerFn } from "orval";

// Server-sent event streams are read with the browser's EventSource, not a
// generated fetch client
const withoutEventStreams: InputTransformerFn = (spec) => {
  for (const path of Object.values(spec.paths ?? {})) {
    for (const method of ["get", "post"] as const) {
      const ok = path?.[method]?.responses?.["200"];
      if (ok && "content" in ok && ok.content?.["text/event-stream"]) {
        delete path[method];
      }
    }
  }
  return spec;
};

export default defineConfig({
  // HTTP client generation
  clients: {
    input: {
      target: "../backend/internal/api/openapi.yaml",
      override: { transformer: withoutEventStreams },
    },
    output: {
      mode: "tags-split",
      client: "react-query",
      httpClient: "fetch",
      target: "src/api/endpoints",
      schemas: "src/api/models",
      mock: true,
      // Remove stale generated files (and their barrel exports) that no
      // longer correspond to a schema/endpoint in the current spec.
      clean: true,
      // Relative so the same bundle works on localhost, previews and prod.
      // The '/api' prefix is stripped by the Vite dev proxy in development and
      // by the Netlify proxy in production, before the backend sees it.
      baseUrl: "/api",
      override: {
        fetch: {
          // Return the response body directly and throw on non-2xx, so
          // TanStack Query surfaces failures through its `error` state.
          includeHttpResponseReturnType: false,
          forceSuccessResponse: true,
        },
      },
    },
  },
  zodSchemas: {
    output: {
      client: "zod",
      mode: "single",
      target: "./src/api/schemas",
      override: {
        zod: {
          // Prefer Mini for more tree-shakeable generated schemas.
          variant: "mini",
          version: 4,
        },
      },
    },
    input: {
      // Path or URL to our openapi spec
      target: "../backend/internal/api/openapi.yaml",
      override: { transformer: withoutEventStreams },
    },
  },
});
