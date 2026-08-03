import { useState, useCallback, useMemo } from 'react';
import {
  Search,
  AlertCircle,
  Copy,
  ExternalLink,
  FileText,
  Database,
  GitBranch,
  Shield,
  ChevronRight,
  Zap,
  CheckCircle2,
} from 'lucide-react';
import { Card, CardHeader, CardTitle, CardDescription } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Badge } from '@/components/ui/Badge';
import { VerdictBadge, ScoreRing, ScoreBar } from '@/components/ui/Score';
import { Alert } from '@/components/ui/Alert';
import { Skeleton, SkeletonText } from '@/components/ui/Skeleton';
import { cn } from '@/lib/cn';
import { api } from '@/lib/api';
import type { EnrichResponse, EvidenceItem, CorrelationItem } from '@/lib/api';
import { addEnrichmentResult } from '@/lib/history';

const IOC_TYPES = [
  { value: '', label: 'Auto-detect' },
  { value: 'ipv4', label: 'IPv4' },
  { value: 'ipv6', label: 'IPv6' },
  { value: 'domain', label: 'Domain' },
  { value: 'url', label: 'URL' },
  { value: 'email', label: 'Email' },
  { value: 'md5', label: 'MD5' },
  { value: 'sha1', label: 'SHA1' },
  { value: 'sha256', label: 'SHA256' },
] as const;

const EXAMPLE_IOCS = [
  '8.8.8.8',
  'example.com',
  'https://malware.example.com/payload',
  'd41d8cd98f00b204e9800998ecf8427e',
];

const correlationIcon: Record<string, typeof GitBranch> = {
  domain: Database,
  ip: GitBranch,
  hash: FileText,
  url: ExternalLink,
  email: ExternalLink,
};

function getCorrelationIcon(kind: string): typeof GitBranch {
  const key = kind.toLowerCase();
  for (const [k, Icon] of Object.entries(correlationIcon)) {
    if (key.includes(k)) return Icon;
  }
  return GitBranch;
}

function formatValue(value: unknown): string {
  if (value === null || value === undefined) return '—';
  if (typeof value === 'string') return value;
  if (typeof value === 'number' || typeof value === 'boolean') return String(value);
  try {
    return JSON.stringify(value);
  } catch {
    return String(value);
  }
}

function formatTimestamp(ts: string): string {
  try {
    const d = new Date(ts);
    if (Number.isNaN(d.getTime())) return ts;
    return d.toLocaleString(undefined, {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  } catch {
    return ts;
  }
}

function useCopy(): { copied: boolean; copy: (text: string) => void } {
  const [copied, setCopied] = useState(false);
  const copy = useCallback((text: string) => {
    void navigator.clipboard.writeText(text).then(() => {
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1500);
    });
  }, []);
  return { copied, copy };
}

function CopyButton({ value, className }: { value: string; className?: string }): JSX.Element {
  const { copied, copy } = useCopy();
  return (
    <button
      type="button"
      onClick={() => copy(value)}
      className={cn(
        'inline-flex items-center gap-1.5 rounded-md px-2 py-1 text-xs font-medium',
        'text-content-tertiary hover:text-content-primary hover:bg-surface-tertiary',
        'transition-all duration-175 ease-out-expo',
        className,
      )}
      title="Copy to clipboard"
    >
      {copied ? (
        <CheckCircle2 className="h-3.5 w-3.5 text-success-500" />
      ) : (
        <Copy className="h-3.5 w-3.5" />
      )}
      {copied ? 'Copied' : 'Copy'}
    </button>
  );
}

function ScoreRingStat({
  score,
  label,
}: {
  score: number;
  label: string;
}): JSX.Element {
  return (
    <div className="flex flex-col items-center gap-2">
      <ScoreRing score={score} size={72} label={label} />
    </div>
  );
}

function EvidenceRow({ item }: { item: EvidenceItem }): JSX.Element {
  return (
    <div className="group flex flex-col gap-2 rounded-md border border-border-subtle bg-surface-primary px-4 py-3 transition-all duration-175 ease-out-expo hover:border-border-default hover:bg-surface-secondary">
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <span className="text-xs font-semibold uppercase tracking-wide text-content-tertiary">
            {item.field}
          </span>
          <span className="truncate font-mono text-sm text-content-primary" title={formatValue(item.value)}>
            {formatValue(item.value)}
          </span>
        </div>
        <Badge variant="info" size="xs" className="flex-shrink-0">
          {item.source}
        </Badge>
      </div>
      <div className="flex items-center justify-between gap-4">
        <ScoreBar score={item.confidence} className="flex-1" />
        <span className="flex-shrink-0 text-2xs text-content-tertiary">
          {formatTimestamp(item.observed_at)}
        </span>
      </div>
    </div>
  );
}

function CorrelationRow({ item }: { item: CorrelationItem }): JSX.Element {
  const Icon = getCorrelationIcon(item.kind);
  return (
    <div className="group flex items-start gap-3 rounded-md border border-border-subtle bg-surface-primary px-3 py-2.5 transition-all duration-175 ease-out-expo hover:border-border-default hover:bg-surface-secondary">
      <div className="mt-0.5 flex h-7 w-7 flex-shrink-0 items-center justify-center rounded-md bg-surface-tertiary text-content-secondary">
        <Icon className="h-3.5 w-3.5" />
      </div>
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <div className="flex items-center justify-between gap-2">
          <span className="truncate font-mono text-xs text-content-primary" title={item.value}>
            {item.value}
          </span>
          <span className="flex-shrink-0 text-2xs font-medium uppercase tracking-wide text-content-tertiary">
            {item.kind}
          </span>
        </div>
        <div className="flex items-center justify-between gap-2">
          <span className="text-2xs text-content-tertiary">{item.relation}</span>
          <div className="flex items-center gap-1.5">
            <div className="h-1 w-12 rounded-full bg-surface-tertiary">
              <div
                className="h-full rounded-full bg-accent-500"
                style={{ width: `${Math.min(Math.max(item.confidence, 0), 100)}%` }}
              />
            </div>
            <span className="text-2xs font-semibold tabular-nums text-content-secondary">
              {Math.round(item.confidence)}
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}

function LoadingState(): JSX.Element {
  return (
    <div className="flex flex-col gap-4 animate-fade-in">
      <Card>
        <div className="flex items-center justify-between mb-6">
          <div className="flex items-center gap-3">
            <Skeleton className="h-6 w-48" />
            <Skeleton className="h-6 w-20 rounded-full" />
          </div>
          <Skeleton className="h-8 w-24 rounded-full" />
        </div>
        <div className="grid grid-cols-4 gap-6">
          {Array.from({ length: 4 }).map((_, i) => (
            <div key={i} className="flex flex-col items-center gap-2">
              <Skeleton className="h-[72px] w-[72px] rounded-full" />
              <Skeleton className="h-3 w-16" />
            </div>
          ))}
        </div>
      </Card>
      <div className="grid grid-cols-3 gap-4">
        <Card className="col-span-2">
          <Skeleton className="h-5 w-32 mb-4" />
          <div className="space-y-3">
            {Array.from({ length: 4 }).map((_, i) => (
              <SkeletonText key={i} lines={2} />
            ))}
          </div>
        </Card>
        <Card>
          <Skeleton className="h-5 w-28 mb-4" />
          <div className="space-y-3">
            {Array.from({ length: 3 }).map((_, i) => (
              <SkeletonText key={i} lines={2} />
            ))}
          </div>
        </Card>
      </div>
    </div>
  );
}

function EmptyCorrelations(): JSX.Element {
  return (
    <div className="flex flex-col items-center justify-center gap-2 py-10 text-center">
      <div className="flex h-10 w-10 items-center justify-center rounded-full bg-surface-tertiary text-content-tertiary">
        <GitBranch className="h-5 w-5" />
      </div>
      <p className="text-sm font-medium text-content-secondary">No correlations found</p>
      <p className="text-xs text-content-tertiary">
        This indicator has no linked entities across providers.
      </p>
    </div>
  );
}

export function EnrichPage(): JSX.Element {
  const [iocValue, setIocValue] = useState('');
  const [iocType, setIocType] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<EnrichResponse | null>(null);
  const [showRaw, setShowRaw] = useState(false);

  const handleEnrich = useCallback(async () => {
    const trimmed = iocValue.trim();
    if (!trimmed || loading) return;
    setLoading(true);
    setError(null);
    setResult(null);
    try {
      const res = await api.enrich({
        ioc_value: trimmed,
        ioc_type: iocType || undefined,
      });
      setResult(res);
      addEnrichmentResult(res);
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Enrichment request failed.';
      setError(message);
    } finally {
      setLoading(false);
    }
  }, [iocValue, iocType, loading]);

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent<HTMLInputElement>) => {
      if (e.key === 'Enter') {
        e.preventDefault();
        void handleEnrich();
      }
    },
    [handleEnrich],
  );

  const handleExample = useCallback((value: string) => {
    setIocValue(value);
    setError(null);
  }, []);

  const evidence = useMemo<EvidenceItem[]>(() => result?.evidence ?? [], [result]);
  const correlations = useMemo<CorrelationItem[]>(
    () => result?.correlations ?? [],
    [result],
  );
  const providers = useMemo<string[]>(() => result?.providers ?? [], [result]);

  const rawJson = useMemo(() => {
    if (!result) return '';
    try {
      return JSON.stringify(result, null, 2);
    } catch {
      return String(result);
    }
  }, [result]);

  return (
    <div className="mx-auto max-w-5xl px-6 py-6">
      {/* Page header */}
      <header className="mb-6 flex flex-col gap-1">
        <div className="flex items-center gap-2">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-accent-50 text-accent-600 dark:bg-accent-950 dark:text-accent-400">
            <Shield className="h-5 w-5" />
          </div>
          <h1 className="text-xl font-semibold text-content-primary">Enrich IOC</h1>
        </div>
        <p className="text-sm text-content-secondary">
          Submit an indicator for multi-provider enrichment, scoring, and correlation analysis
        </p>
      </header>

      <div className="flex flex-col gap-4">
        {/* Input section */}
        <Card padding="lg">
          <div className="flex flex-col gap-4">
            <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
              <div className="flex-1">
                <label
                  htmlFor="ioc-value"
                  className="mb-1.5 block text-xs font-medium text-content-secondary"
                >
                  Indicator value
                </label>
                <Input
                  id="ioc-value"
                  leftIcon={<Search className="h-4 w-4" />}
                  placeholder="Enter an IP, domain, URL, hash, or email…"
                  value={iocValue}
                  onChange={(e) => setIocValue(e.target.value)}
                  onKeyDown={handleKeyDown}
                  autoComplete="off"
                  spellCheck={false}
                  className="h-11 text-sm"
                />
              </div>
              <div className="sm:w-44">
                <label
                  htmlFor="ioc-type"
                  className="mb-1.5 block text-xs font-medium text-content-secondary"
                >
                  Type
                </label>
                <div className="relative">
                  <select
                    id="ioc-type"
                    value={iocType}
                    onChange={(e) => setIocType(e.target.value)}
                    className={cn(
                      'h-11 w-full appearance-none rounded-md border border-border-default bg-surface-primary pl-3.5 pr-9 text-sm text-content-primary',
                      'hover:border-border-strong focus:outline-none focus:ring-2 focus:ring-accent-500/30 focus:border-accent-500',
                      'transition-all duration-175 ease-out-expo cursor-pointer',
                    )}
                  >
                    {IOC_TYPES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                  <ChevronRight className="pointer-events-none absolute right-3 top-1/2 h-4 w-4 -translate-y-1/2 rotate-90 text-content-tertiary" />
                </div>
              </div>
              <Button
                size="lg"
                leftIcon={<Zap className="h-4 w-4" />}
                onClick={handleEnrich}
                loading={loading}
                disabled={!iocValue.trim()}
                className="sm:h-11"
              >
                Enrich
              </Button>
            </div>

            {/* Example chips */}
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-xs text-content-tertiary">Examples:</span>
              {EXAMPLE_IOCS.map((ex) => (
                <button
                  key={ex}
                  type="button"
                  onClick={() => handleExample(ex)}
                  className={cn(
                    'rounded-full border border-border-subtle bg-surface-secondary px-2.5 py-1 font-mono text-xs text-content-secondary',
                    'hover:border-border-default hover:bg-surface-tertiary hover:text-content-primary',
                    'transition-all duration-175 ease-out-expo',
                  )}
                >
                  {ex}
                </button>
              ))}
            </div>
          </div>
        </Card>

        {/* Loading state */}
        {loading && <LoadingState />}

        {/* Error state */}
        {error && !loading && (
          <Alert variant="danger" title="Enrichment failed" onClose={() => setError(null)}>
            <div className="flex items-center gap-2">
              <AlertCircle className="h-4 w-4 flex-shrink-0" />
              <span className="break-all">{error}</span>
            </div>
          </Alert>
        )}

        {/* Results */}
        {result && !loading && (
          <div className="flex flex-col gap-4 animate-fade-in-up">
            {/* Summary card */}
            <Card padding="lg">
              <div className="flex flex-col gap-6">
                <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                  <div className="flex min-w-0 flex-col gap-2">
                    <div className="flex items-center gap-2">
                      <span className="truncate font-mono text-lg font-semibold text-content-primary" title={result.ioc_value}>
                        {result.ioc_value}
                      </span>
                      <CopyButton value={result.ioc_value} />
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge variant="neutral" size="sm">
                        {result.ioc_type}
                      </Badge>
                      <VerdictBadge verdict={result.verdict} size="lg" />
                      {providers.length > 0 && (
                        <Badge variant="info" size="sm" dot>
                          {providers.length} {providers.length === 1 ? 'provider' : 'providers'}
                        </Badge>
                      )}
                    </div>
                  </div>
                  <div className="flex flex-shrink-0 flex-col items-start gap-1 sm:items-end">
                    <span className="text-2xs uppercase tracking-wide text-content-tertiary">
                      Last enriched
                    </span>
                    <span className="text-xs font-medium text-content-secondary">
                      {formatTimestamp(result.timestamp)}
                    </span>
                  </div>
                </div>

                {/* Score rings */}
                <div className="grid grid-cols-2 gap-4 border-t border-border-subtle pt-6 sm:grid-cols-4">
                  <ScoreRingStat score={result.threat_score} label="Threat" />
                  <ScoreRingStat score={result.confidence_score} label="Confidence" />
                  <ScoreRingStat score={result.reputation_score} label="Reputation" />
                  <ScoreRingStat score={result.evidence_score} label="Evidence" />
                </div>

                {/* Providers list */}
                {providers.length > 0 && (
                  <div className="flex flex-wrap items-center gap-2 border-t border-border-subtle pt-4">
                    <span className="flex items-center gap-1.5 text-xs font-medium text-content-tertiary">
                      <Database className="h-3.5 w-3.5" />
                      Sources
                    </span>
                    {providers.map((p) => (
                      <Badge key={p} variant="default" size="xs">
                        {p}
                      </Badge>
                    ))}
                  </div>
                )}
              </div>
            </Card>

            {/* Evidence + Correlations */}
            <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
              {/* Evidence panel */}
              <Card className="lg:col-span-2" padding="md">
                <CardHeader>
                  <div className="flex items-center gap-2">
                    <FileText className="h-4 w-4 text-content-tertiary" />
                    <CardTitle>Evidence</CardTitle>
                    <Badge variant="neutral" size="xs">
                      {evidence.length}
                    </Badge>
                  </div>
                  <CardDescription>Field-level observations from providers</CardDescription>
                </CardHeader>
                {evidence.length > 0 ? (
                  <div className="flex flex-col gap-2">
                    {evidence.map((item, idx) => (
                      <EvidenceRow key={`${item.field}-${idx}`} item={item} />
                    ))}
                  </div>
                ) : (
                  <div className="flex flex-col items-center justify-center gap-2 py-10 text-center">
                    <div className="flex h-10 w-10 items-center justify-center rounded-full bg-surface-tertiary text-content-tertiary">
                      <FileText className="h-5 w-5" />
                    </div>
                    <p className="text-sm font-medium text-content-secondary">No evidence collected</p>
                    <p className="text-xs text-content-tertiary">
                      Providers returned no field-level observations for this indicator.
                    </p>
                  </div>
                )}
              </Card>

              {/* Correlations panel */}
              <Card padding="md">
                <CardHeader>
                  <div className="flex items-center gap-2">
                    <GitBranch className="h-4 w-4 text-content-tertiary" />
                    <CardTitle>Correlations</CardTitle>
                    {correlations.length > 0 && (
                      <Badge variant="neutral" size="xs">
                        {correlations.length}
                      </Badge>
                    )}
                  </div>
                  <CardDescription>Linked entities</CardDescription>
                </CardHeader>
                {correlations.length > 0 ? (
                  <div className="flex flex-col gap-2">
                    {correlations.map((item, idx) => (
                      <CorrelationRow key={`${item.kind}-${idx}`} item={item} />
                    ))}
                  </div>
                ) : (
                  <EmptyCorrelations />
                )}
              </Card>
            </div>

            {/* Raw JSON panel */}
            <Card padding="none">
              <button
                type="button"
                onClick={() => setShowRaw((s) => !s)}
                className={cn(
                  'flex w-full items-center justify-between px-5 py-4 text-left',
                  'transition-colors duration-175 ease-out-expo hover:bg-surface-secondary',
                )}
              >
                <div className="flex items-center gap-2">
                  <FileText className="h-4 w-4 text-content-tertiary" />
                  <CardTitle>Raw Response</CardTitle>
                  <Badge variant="neutral" size="xs">
                    JSON
                  </Badge>
                </div>
                <ChevronRight
                  className={cn(
                    'h-4 w-4 text-content-tertiary transition-transform duration-200 ease-out-expo',
                    showRaw && 'rotate-90',
                  )}
                />
              </button>
              {showRaw && (
                <div className="border-t border-border-subtle">
                  <pre className="max-h-96 overflow-auto bg-surface-secondary p-4 font-mono text-xs leading-relaxed text-content-secondary">
                    <code>{rawJson}</code>
                  </pre>
                </div>
              )}
            </Card>
          </div>
        )}
      </div>
    </div>
  );
}
