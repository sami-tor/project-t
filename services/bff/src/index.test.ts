import { describe, it, expect } from 'vitest';
import { app } from './index';

interface HealthBody {
  status: string;
}

interface VersionBody {
  version: string;
  service: string;
}

describe('BFF routes', () => {
  it('GET /healthz returns SERVING', async () => {
    const res = await app.request('/healthz');
    expect(res.status).toBe(200);
    const body = (await res.json()) as HealthBody;
    expect(body.status).toBe('SERVING');
  });

  it('GET /readyz returns SERVING', async () => {
    const res = await app.request('/readyz');
    expect(res.status).toBe(200);
    const body = (await res.json()) as HealthBody;
    expect(body.status).toBe('SERVING');
  });

  it('GET /version returns version and service', async () => {
    const res = await app.request('/version');
    expect(res.status).toBe(200);
    const body = (await res.json()) as VersionBody;
    expect(body.version).toBe('0.1.0');
    expect(body.service).toBe('projectt-bff');
  });

  it('GET /api/v1/health returns SERVING', async () => {
    const res = await app.request('/api/v1/health');
    expect(res.status).toBe(200);
    const body = (await res.json()) as HealthBody;
    expect(body.status).toBe('SERVING');
  });
});
