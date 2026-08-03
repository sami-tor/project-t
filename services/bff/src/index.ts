import { serve } from '@hono/node-server';
import { Hono } from 'hono';

export const app = new Hono();

app.get('/healthz', (c) =>
  c.json({ status: 'SERVING', message: 'bff ready' }),
);

app.get('/readyz', (c) =>
  c.json({ status: 'SERVING', message: 'bff ready' }),
);

app.get('/version', (c) =>
  c.json({
    version: '0.1.0',
    service: 'projectt-bff',
  }),
);

app.get('/api/v1/health', (c) =>
  c.json({ status: 'SERVING', message: 'api ok' }),
);

const port = Number(process.env.PORT ?? 3001);

// Only start the server when this file is the entry point (not when imported by tests).
if (import.meta.url === `file://${process.argv[1]}`) {
  serve(
    { fetch: app.fetch, port },
    (info) => {
      console.log(`projectt-bff listening on http://localhost:${info.port}`);
    },
  );
}
