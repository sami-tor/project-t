/**
 * API client for the Project-T gateway.
 * All endpoints are proxied via Vite dev server to localhost:8080.
 */

const BASE_URL = '/api/v1';

export interface EnrichRequest {
  ioc_type?: string;
  ioc_value: string;
  tenant_id?: string;
  providers?: string[];
}

export interface EvidenceItem {
  field: string;
  value: unknown;
  source: string;
  confidence: number;
  observed_at: string;
}

export interface CorrelationItem {
  kind: string;
  value: string;
  relation: string;
  confidence: number;
}

export interface EnrichResponse {
  id: string;
  ioc_type: string;
  ioc_value: string;
  original_value: string;
  verdict: string;
  threat_score: number;
  confidence_score: number;
  reputation_score: number;
  evidence_score: number;
  evidence: EvidenceItem[] | null;
  providers: string[] | null;
  correlations: CorrelationItem[] | null;
  timestamp: string;
}

export interface ProviderInfo {
  id: string;
  version: string;
  supported_types: string[];
  operations: string[];
  rate_limit_rps: number;
}

export interface ProvidersResponse {
  count: number;
  providers: ProviderInfo[];
}

export interface IOCListResponse {
  count: number;
  items: EnrichResponse[];
}

export interface HealthResponse {
  status: string;
  checks: Record<string, unknown>;
}

export interface VersionInfo {
  version: string;
  commit: string;
  build_time: string;
  go_version: string;
  service: string;
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body?.error?.message ?? `HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

async function fetchRaw<T>(path: string): Promise<T> {
  const res = await fetch(path);
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json() as Promise<T>;
}

export const api = {
  health: () => fetchRaw<HealthResponse>('/healthz'),
  readyz: () => fetchRaw<HealthResponse>('/readyz'),
  version: () => fetchRaw<VersionInfo>('/version'),
  enrich: (req: EnrichRequest) =>
    request<EnrichResponse>('/enrich', { method: 'POST', body: JSON.stringify(req) }),
  listIOCs: (limit?: number) =>
    request<IOCListResponse>(`/iocs${limit ? `?limit=${limit}` : ''}`),
  listProviders: () => request<ProvidersResponse>('/providers'),
  getProvider: (id: string) => request<ProviderInfo>(`/providers/${id}`),
};
