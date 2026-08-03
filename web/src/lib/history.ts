import { useEffect, useState, useCallback } from 'react';
import { useQuery } from '@tanstack/react-query';
import type { EnrichResponse } from '@/lib/api';
import { api } from '@/lib/api';

/**
 * Enrichment history store — merges locally-enriched results with the
 * gateway's in-memory history so every page shows real data. LocalStorage
 * keeps the user's own session, TanStack Query fetches recent server-side
 * history on load, and new results are broadcast to all subscribers.
 */

const STORAGE_KEY = 'projectt-enrichment-history';
const MAX_ENTRIES = 500;

export interface StoredIOC extends EnrichResponse {
  stored_at: string;
}

interface ServerList {
  items: EnrichResponse[];
  count: number;
}

function loadFromStorage(): StoredIOC[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw) as StoredIOC[];
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

function saveToStorage(items: StoredIOC[]): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(items.slice(0, MAX_ENTRIES)));
  } catch {
    // localStorage full or unavailable — silently ignore
  }
}

// In-memory subscribers for cross-component updates
type Listener = () => void;
const listeners = new Set<Listener>();
let cache: StoredIOC[] | null = null;

function getCache(): StoredIOC[] {
  if (cache === null) cache = loadFromStorage();
  return cache;
}

function setCache(items: StoredIOC[]): void {
  cache = items;
  saveToStorage(items);
  listeners.forEach((l) => l());
}

function serverToStored(items: EnrichResponse[]): StoredIOC[] {
  return items.map((r) => ({ ...r, stored_at: r.timestamp }));
}

function mergeServerAndLocal(server: EnrichResponse[], local: StoredIOC[]): StoredIOC[] {
  const byValue = new Map<string, StoredIOC>();
  for (const i of serverToStored(server)) {
    byValue.set(i.ioc_value, i);
  }
  for (const i of local) {
    const existing = byValue.get(i.ioc_value);
    if (!existing || new Date(i.stored_at) > new Date(existing.stored_at)) {
      byValue.set(i.ioc_value, i);
    }
  }
  return Array.from(byValue.values())
    .sort((a, b) => new Date(b.stored_at).getTime() - new Date(a.stored_at).getTime())
    .slice(0, MAX_ENTRIES);
}

export function addEnrichmentResult(result: EnrichResponse): void {
  const items = getCache();
  const filtered = items.filter((i) => i.ioc_value !== result.ioc_value);
  const entry: StoredIOC = { ...result, stored_at: new Date().toISOString() };
  setCache([entry, ...filtered].slice(0, MAX_ENTRIES));
}

export function clearHistory(): void {
  setCache([]);
}

export function useHistory(): {
  items: StoredIOC[];
  add: (result: EnrichResponse) => void;
  clear: () => void;
  stats: HistoryStats;
  isLoading: boolean;
} {
  const [items, setItems] = useState<StoredIOC[]>(() => getCache());

  const { data, isLoading } = useQuery<ServerList>({
    queryKey: ['ioc-history'],
    queryFn: () => api.listIOCs(100),
    refetchInterval: 5000,
    staleTime: 5000,
  });

  useEffect(() => {
    if (data?.items) {
      const merged = mergeServerAndLocal(data.items, getCache());
      setCache(merged);
    }
  }, [data]);

  useEffect(() => {
    const listener: Listener = () => setItems(getCache());
    listeners.add(listener);
    return () => { listeners.delete(listener); };
  }, []);

  const add = useCallback((result: EnrichResponse) => addEnrichmentResult(result), []);
  const clear = useCallback(() => clearHistory(), []);

  const stats = computeStats(items);

  return { items, add, clear, stats, isLoading };
}

export interface HistoryStats {
  total: number;
  malicious: number;
  suspicious: number;
  benign: number;
  unknown: number;
  avgThreat: number;
  avgConfidence: number;
  avgReputation: number;
  avgEvidence: number;
  verdictCounts: { verdict: string; count: number }[];
  typeCounts: { type: string; count: number }[];
  recentActivity: { date: string; count: number }[];
  topThreats: StoredIOC[];
  allCorrelations: { ioc_value: string; kind: string; value: string; relation: string; confidence: number }[];
  evidenceCount: number;
  providerCount: number;
}

function computeStats(items: StoredIOC[]): HistoryStats {
  const total = items.length;
  if (total === 0) {
    return {
      total: 0, malicious: 0, suspicious: 0, benign: 0, unknown: 0,
      avgThreat: 0, avgConfidence: 0, avgReputation: 0, avgEvidence: 0,
      verdictCounts: [], typeCounts: [], recentActivity: [],
      topThreats: [], allCorrelations: [], evidenceCount: 0, providerCount: 0,
    };
  }

  const verdicts = { malicious: 0, suspicious: 0, benign: 0, unknown: 0 };
  const typeMap: Record<string, number> = {};
  const providerSet = new Set<string>();
  let evidenceCount = 0;
  let sumThreat = 0, sumConfidence = 0, sumReputation = 0, sumEvidence = 0;
  const allCorrelations: HistoryStats['allCorrelations'] = [];

  for (const item of items) {
    verdicts[item.verdict as keyof typeof verdicts] = (verdicts[item.verdict as keyof typeof verdicts] ?? 0) + 1;
    typeMap[item.ioc_type] = (typeMap[item.ioc_type] ?? 0) + 1;
    sumThreat += item.threat_score;
    sumConfidence += item.confidence_score;
    sumReputation += item.reputation_score;
    sumEvidence += item.evidence_score;
    evidenceCount += item.evidence?.length ?? 0;
    item.providers?.forEach((p) => providerSet.add(p));
    item.correlations?.forEach((c) => allCorrelations.push({ ioc_value: item.ioc_value, ...c }));
  }

  const verdictCounts = [
    { verdict: 'malicious', count: verdicts.malicious },
    { verdict: 'suspicious', count: verdicts.suspicious },
    { verdict: 'benign', count: verdicts.benign },
    { verdict: 'unknown', count: verdicts.unknown },
  ].filter((v) => v.count > 0);

  const typeCounts = Object.entries(typeMap).map(([type, count]) => ({ type, count })).sort((a, b) => b.count - a.count);

  const dayMap: Record<string, number> = {};
  for (const item of items) {
    const day = item.stored_at.split('T')[0];
    dayMap[day] = (dayMap[day] ?? 0) + 1;
  }
  const recentActivity = Object.entries(dayMap)
    .map(([date, count]) => ({ date, count }))
    .sort((a, b) => a.date.localeCompare(b.date))
    .slice(-7);

  const topThreats = [...items].sort((a, b) => b.threat_score - a.threat_score).slice(0, 6);

  return {
    total,
    malicious: verdicts.malicious,
    suspicious: verdicts.suspicious,
    benign: verdicts.benign,
    unknown: verdicts.unknown,
    avgThreat: sumThreat / total,
    avgConfidence: sumConfidence / total,
    avgReputation: sumReputation / total,
    avgEvidence: sumEvidence / total,
    verdictCounts,
    typeCounts,
    recentActivity,
    topThreats,
    allCorrelations,
    evidenceCount,
    providerCount: providerSet.size,
  };
}
