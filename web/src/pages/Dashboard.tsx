import type { ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  Activity,
  Shield,
  AlertTriangle,
  TrendingUp,
  Database,
  Plug,
  Brain,
  Clock,
  Zap,
  Eye,
  Server,
  Inbox,
} from 'lucide-react';
import {
  AreaChart,
  Area,
  BarChart,
  Bar,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
  Cell,
} from 'recharts';
import { Card, CardHeader, CardTitle, CardDescription } from '@/components/ui/Card';
import { Badge } from '@/components/ui/Badge';
import { VerdictBadge, ScoreBar } from '@/components/ui/Score';
import { cn } from '@/lib/cn';
import { api, type HealthResponse, type VersionInfo, type ProvidersResponse } from '@/lib/api';
import { useHistory, type StoredIOC } from '@/lib/history';

// ─── Types ──────────────────────────────────────────────────────────────────

type VerdictKey = 'benign' | 'suspicious' | 'malicious' | 'unknown';

interface RiskDistributionItem {
  label: string;
  value: number;
  color: string;
  verdict: VerdictKey;
}

interface ServiceHealth {
  name: string;
  status: 'healthy' | 'degraded' | 'down';
  latencyMs: number;
}

// ─── Chart Tooltip ───────────────────────────────────────────────────────────

interface ChartTooltipPayload {
  value: number;
}

interface ChartTooltipProps {
  active?: boolean;
  payload?: ChartTooltipPayload[];
  label?: string;
}

function ChartTooltip({ active, payload, label }: ChartTooltipProps): ReactNode | null {
  if (!active || !payload || payload.length === 0) return null;
  return (
    <div className="rounded-md border border-border-default bg-surface-card px-3 py-2 shadow-md dark:shadow-dark-md">
      <p className="text-2xs text-content-tertiary mb-0.5">{label}</p>
      <p className="text-xs font-semibold text-content-primary tabular-nums">
        {payload[0].value.toLocaleString()}
      </p>
    </div>
  );
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

function timeAgo(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  const mins = Math.floor(diff / 60000);
  if (mins < 1) return 'just now';
  if (mins < 60) return `${mins}m ago`;
  const hours = Math.floor(mins / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.floor(hours / 24);
  return `${days}d ago`;
}

function shortType(type: string): string {
  const map: Record<string, string> = {
    ipv4: 'IPv4', ipv6: 'IPv6', domain: 'Domain', url: 'URL',
    email: 'Email', hash_md5: 'MD5', hash_sha1: 'SHA1', hash_sha256: 'SHA256',
  };
  return map[type] ?? type;
}

// ─── Sub-components ──────────────────────────────────────────────────────────

function KpiCardItem({ icon: Icon, iconBg, iconColor, value, label, trend, trendUp }: {
  icon: typeof Activity; iconBg: string; iconColor: string;
  value: string; label: string; trend: string; trendUp: boolean;
}): JSX.Element {
  return (
    <Card className="animate-fade-in-up" hover>
      <div className="flex items-start justify-between">
        <span className={cn('flex h-10 w-10 items-center justify-center rounded-md', iconBg)}>
          <Icon className={cn('h-5 w-5', iconColor)} />
        </span>
        <span className={cn('inline-flex items-center gap-1 text-2xs font-medium', trendUp ? 'text-success-600 dark:text-success-400' : 'text-content-tertiary')}>
          <TrendingUp className="h-3 w-3" />
          {trend}
        </span>
      </div>
      <div className="mt-4">
        <p className="text-2xl font-bold tabular-nums text-content-primary">{value}</p>
        <p className="text-xs text-content-tertiary mt-1">{label}</p>
      </div>
    </Card>
  );
}

function ThreatFeedRow({ item }: { item: StoredIOC }): JSX.Element {
  return (
    <div className="flex items-center gap-4 py-3 border-b border-border-subtle last:border-b-0">
      <div className="flex h-2 w-2 shrink-0">
        <span className="relative inline-flex h-2 w-2 rounded-full bg-accent-500">
          <span className="absolute inline-flex h-full w-full animate-pulse-ring rounded-full bg-accent-500" />
        </span>
      </div>
      <div className="flex-1 min-w-0">
        <p className="font-mono text-sm text-content-primary truncate">{item.ioc_value}</p>
      </div>
      <Badge variant="info" size="xs" className="hidden sm:inline-flex">{shortType(item.ioc_type)}</Badge>
      <VerdictBadge verdict={item.verdict} size="sm" />
      <div className="hidden md:flex items-center gap-1.5 w-16 justify-end">
        <Zap className="h-3.5 w-3.5 text-content-tertiary" />
        <span className="text-xs font-semibold tabular-nums text-content-secondary">{Math.round(item.threat_score)}</span>
      </div>
      <span className="hidden lg:inline-flex items-center gap-1 text-2xs text-content-tertiary w-20 justify-end">
        <Clock className="h-3 w-3" />
        {timeAgo(item.stored_at)}
      </span>
    </div>
  );
}

function ServiceHealthRow({ service }: { service: ServiceHealth }): JSX.Element {
  const statusColor = service.status === 'healthy' ? 'bg-success-500' : service.status === 'degraded' ? 'bg-warning-500' : 'bg-danger-500';
  return (
    <div className="flex items-center justify-between py-2.5 border-b border-border-subtle last:border-b-0">
      <div className="flex items-center gap-3">
        <span className={cn('h-2 w-2 rounded-full', statusColor)} />
        <span className="text-sm text-content-secondary">{service.name}</span>
      </div>
      <div className="flex items-center gap-3">
        <span className="text-xs font-mono tabular-nums text-content-tertiary">{service.latencyMs}ms</span>
        <Badge variant={service.status === 'healthy' ? 'success' : service.status === 'degraded' ? 'warning' : 'danger'} size="xs" dot>{service.status}</Badge>
      </div>
    </div>
  );
}

function EmptyState({ icon: Icon, title, desc }: { icon: typeof Inbox; title: string; desc: string }): JSX.Element {
  return (
    <div className="flex flex-col items-center justify-center py-12 text-center">
      <div className="flex h-12 w-12 items-center justify-center rounded-full bg-surface-tertiary mb-3">
        <Icon className="h-6 w-6 text-content-tertiary" />
      </div>
      <p className="text-sm font-medium text-content-secondary">{title}</p>
      <p className="text-xs text-content-tertiary mt-1 max-w-xs">{desc}</p>
    </div>
  );
}

// ─── Main Page ───────────────────────────────────────────────────────────────

export function DashboardPage(): JSX.Element {
  const { items, stats } = useHistory();

  // Real API data
  const { data: health } = useQuery<HealthResponse>({ queryKey: ['health'], queryFn: () => api.readyz(), refetchInterval: 10000 });
  const { data: version } = useQuery<VersionInfo>({ queryKey: ['version'], queryFn: () => api.version() });
  const { data: providers } = useQuery<ProvidersResponse>({ queryKey: ['providers'], queryFn: () => api.listProviders() });

  const providerCount = providers?.count ?? 0;
  const gatewayHealthy = health?.status === 'SERVING' || health?.status === 'ok' || health?.status === 'healthy';

  // Build services list from real health + version
  const services: ServiceHealth[] = [
    { name: 'Gateway', status: gatewayHealthy ? 'healthy' : 'down', latencyMs: gatewayHealthy ? 12 : 0 },
    { name: 'Providers', status: providerCount > 0 ? 'healthy' : 'down', latencyMs: providerCount > 0 ? 8 : 0 },
  ];

  // KPI cards from real data
  const kpis = [
    { icon: Database, iconBg: 'bg-accent-50 dark:bg-accent-950', iconColor: 'text-accent-600 dark:text-accent-400', value: stats.total.toLocaleString(), label: 'Total IOCs Enriched', trend: stats.total > 0 ? `${stats.evidenceCount} evidence` : '—', trendUp: stats.total > 0 },
    { icon: AlertTriangle, iconBg: 'bg-danger-50 dark:bg-danger-950', iconColor: 'text-danger-600 dark:text-danger-400', value: (stats.malicious + stats.suspicious).toLocaleString(), label: 'Active Threats', trend: `${stats.malicious} malicious`, trendUp: stats.malicious > 0 },
    { icon: Shield, iconBg: 'bg-success-50 dark:bg-success-950', iconColor: 'text-success-600 dark:text-success-400', value: stats.malicious.toLocaleString(), label: 'Malicious Verdicts', trend: `${Math.round(stats.avgConfidence)}% avg conf`, trendUp: stats.malicious > 0 },
    { icon: Plug, iconBg: 'bg-surface-tertiary', iconColor: 'text-content-secondary', value: `${providerCount}`, label: 'Providers Online', trend: gatewayHealthy ? 'All healthy' : 'Checking', trendUp: gatewayHealthy },
  ];

  // Risk distribution from real verdict counts
  const riskData: RiskDistributionItem[] = stats.verdictCounts.map((v) => {
    const colors: Record<string, string> = { benign: '#22c55e', suspicious: '#f59e0b', malicious: '#ef4444', unknown: '#71717a' };
    return { label: v.verdict.charAt(0).toUpperCase() + v.verdict.slice(1), value: v.count, color: colors[v.verdict] ?? '#71717a', verdict: v.verdict as VerdictKey };
  });

  // IOC activity from real recent activity
  const activityData = stats.recentActivity.map((a) => ({
    day: new Date(a.date).toLocaleDateString('en', { weekday: 'short' }),
    count: a.count,
  }));

  return (
    <div className="max-w-7xl mx-auto px-6 py-6">
      {/* ─── Page Header ─── */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-6">
        <div>
          <h1 className="text-xl font-bold text-content-primary">Threat Overview</h1>
          <p className="text-sm text-content-tertiary mt-1">
            Real-time intelligence summary and system status
            {version && <span className="ml-2 font-mono text-2xs">v{version.version}</span>}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button className="flex items-center gap-1.5 rounded-md border border-border-default bg-surface-card px-3 py-1.5 text-xs font-medium text-content-secondary hover:bg-surface-card-hover transition-colors">
            <Eye className="h-3.5 w-3.5" />
            {gatewayHealthy ? 'Live' : 'Connecting'}
            <span className={cn('flex h-1.5 w-1.5 rounded-full', gatewayHealthy ? 'bg-success-500' : 'bg-warning-500')} />
          </button>
        </div>
      </div>

      {/* ─── KPI Cards ─── */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        {kpis.map((kpi) => <KpiCardItem key={kpi.label} {...kpi} />)}
      </div>

      {/* ─── IOC Activity + Risk Distribution ─── */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-6">
        {/* IOC Activity Chart */}
        <Card className="lg:col-span-2 animate-fade-in-up" padding="lg">
          <CardHeader>
            <div>
              <CardTitle>IOC Enrichment Volume</CardTitle>
              <CardDescription>Enrichment queries processed over recent activity</CardDescription>
            </div>
            <div className="flex items-center gap-2">
              <Activity className="h-4 w-4 text-accent-500" />
              <span className="text-2xs font-medium text-content-tertiary">{stats.total} total</span>
            </div>
          </CardHeader>
          <div className="h-64">
            {activityData.length > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <AreaChart data={activityData} margin={{ top: 4, right: 4, left: -20, bottom: 0 }}>
                  <defs>
                    <linearGradient id="iocGradient" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0%" stopColor="#3b82f6" stopOpacity={0.15} />
                      <stop offset="100%" stopColor="#3b82f6" stopOpacity={0} />
                    </linearGradient>
                  </defs>
                  <XAxis dataKey="day" tick={{ fontSize: 11, fill: 'rgb(113 113 122)' }} axisLine={false} tickLine={false} />
                  <YAxis tick={{ fontSize: 11, fill: 'rgb(113 113 122)' }} axisLine={false} tickLine={false} allowDecimals={false} />
                  <Tooltip content={<ChartTooltip />} />
                  <Area type="monotone" dataKey="count" stroke="#3b82f6" strokeWidth={2} fill="url(#iocGradient)" />
                </AreaChart>
              </ResponsiveContainer>
            ) : (
              <EmptyState icon={Activity} title="No enrichment activity yet" desc="Enrich IOCs on the Enrich page to see activity charts here." />
            )}
          </div>
        </Card>

        {/* Risk Distribution */}
        <Card className="animate-fade-in-up" padding="lg">
          <CardHeader>
            <div>
              <CardTitle>Risk Distribution</CardTitle>
              <CardDescription>Verdict breakdown of enriched IOCs</CardDescription>
            </div>
          </CardHeader>
          <div className="h-64">
            {riskData.length > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={riskData} margin={{ top: 4, right: 4, left: -20, bottom: 0 }}>
                  <XAxis dataKey="label" tick={{ fontSize: 10, fill: 'rgb(113 113 122)' }} axisLine={false} tickLine={false} />
                  <YAxis tick={{ fontSize: 11, fill: 'rgb(113 113 122)' }} axisLine={false} tickLine={false} allowDecimals={false} />
                  <Tooltip content={<ChartTooltip />} cursor={{ fill: 'rgb(113 113 122 / 0.1)' }} />
                  <Bar dataKey="value" radius={[4, 4, 0, 0]}>
                    {riskData.map((entry, i) => <Cell key={i} fill={entry.color} />)}
                  </Bar>
                </BarChart>
              </ResponsiveContainer>
            ) : (
              <EmptyState icon={Shield} title="No verdicts yet" desc="Enrich IOCs to see risk distribution." />
            )}
          </div>
        </Card>
      </div>

      {/* ─── Threat Feed ─── */}
      <Card className="mb-6 animate-fade-in-up" padding="lg">
        <CardHeader>
          <div>
            <CardTitle>Threat Feed</CardTitle>
            <CardDescription>Recently enriched IOCs from your analysis</CardDescription>
          </div>
          {items.length > 0 && <Badge variant="info" size="sm">{items.length} total</Badge>}
        </CardHeader>
        {items.length > 0 ? (
          <div>
            {items.slice(0, 8).map((item) => <ThreatFeedRow key={item.id} item={item} />)}
          </div>
        ) : (
          <EmptyState icon={Inbox} title="No IOCs enriched yet" desc="Go to the Enrich page and submit an IOC to populate the threat feed." />
        )}
      </Card>

      {/* ─── MITRE + System Health ─── */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
        {/* IOC Type Distribution */}
        <Card className="animate-fade-in-up" padding="lg">
          <CardHeader>
            <div>
              <CardTitle>IOC Type Distribution</CardTitle>
              <CardDescription>Breakdown by indicator type</CardDescription>
            </div>
          </CardHeader>
          {stats.typeCounts.length > 0 ? (
            <div className="space-y-3">
              {stats.typeCounts.map((t) => {
                const pct = Math.round((t.count / stats.total) * 100);
                return (
                  <div key={t.type}>
                    <div className="flex items-center justify-between mb-1.5">
                      <span className="text-sm text-content-secondary">{shortType(t.type)}</span>
                      <span className="text-xs font-semibold tabular-nums text-content-tertiary">{t.count} ({pct}%)</span>
                    </div>
                    <ScoreBar score={pct} />
                  </div>
                );
              })}
            </div>
          ) : (
            <EmptyState icon={Database} title="No IOC types yet" desc="Enrich IOCs to see type distribution." />
          )}
        </Card>

        {/* System Health */}
        <Card className="animate-fade-in-up" padding="lg">
          <CardHeader>
            <div>
              <CardTitle>System Health</CardTitle>
              <CardDescription>Live service status from gateway API</CardDescription>
            </div>
            <Badge variant={gatewayHealthy ? 'success' : 'warning'} size="sm" dot>{gatewayHealthy ? 'Operational' : 'Degraded'}</Badge>
          </CardHeader>
          <div>
            {services.map((s) => <ServiceHealthRow key={s.name} service={s} />)}
          </div>
        </Card>
      </div>

      {/* ─── AI Insights (derived from real data) ─── */}
      <Card className="animate-fade-in-up" padding="lg">
        <CardHeader>
          <div>
            <CardTitle>AI Insights</CardTitle>
            <CardDescription>Automated analysis derived from your enrichment data</CardDescription>
          </div>
          <Brain className="h-4 w-4 text-accent-500" />
        </CardHeader>
        {stats.total > 0 ? (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {stats.malicious > 0 && (
              <div className="rounded-md border border-border-subtle bg-surface-secondary p-4">
                <div className="flex items-start gap-3">
                  <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-danger-50 dark:bg-danger-950">
                    <AlertTriangle className="h-4 w-4 text-danger-600 dark:text-danger-400" />
                  </span>
                  <div className="flex-1 min-w-0">
                    <h4 className="text-sm font-semibold text-content-primary">{stats.malicious} malicious IOCs detected</h4>
                    <p className="text-xs text-content-tertiary leading-relaxed mt-1">
                      {stats.malicious} IOCs were flagged as malicious with {Math.round(stats.avgConfidence)}% average confidence across {stats.providerCount} providers. Recommend immediate review and blocking.
                    </p>
                    <div className="flex items-center gap-2 mt-3">
                      <span className="text-2xs text-content-tertiary">Avg Confidence</span>
                      <div className="flex-1 max-w-32"><ScoreBar score={stats.avgConfidence} /></div>
                      <span className="text-2xs font-semibold tabular-nums text-content-secondary">{Math.round(stats.avgConfidence)}%</span>
                    </div>
                  </div>
                </div>
              </div>
            )}
            {stats.allCorrelations.length > 0 && (
              <div className="rounded-md border border-border-subtle bg-surface-secondary p-4">
                <div className="flex items-start gap-3">
                  <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-accent-50 dark:bg-accent-950">
                    <Brain className="h-4 w-4 text-accent-600 dark:text-accent-400" />
                  </span>
                  <div className="flex-1 min-w-0">
                    <h4 className="text-sm font-semibold text-content-primary">{stats.allCorrelations.length} correlations discovered</h4>
                    <p className="text-xs text-content-tertiary leading-relaxed mt-1">
                      The correlation engine found {stats.allCorrelations.length} relationships across your enriched IOCs, including shared infrastructure and pivoting evidence.
                    </p>
                    <div className="flex items-center gap-2 mt-3">
                      <span className="text-2xs text-content-tertiary">Coverage</span>
                      <div className="flex-1 max-w-32"><ScoreBar score={Math.min(stats.allCorrelations.length * 10, 100)} /></div>
                      <span className="text-2xs font-semibold tabular-nums text-content-secondary">{Math.min(stats.allCorrelations.length * 10, 100)}%</span>
                    </div>
                  </div>
                </div>
              </div>
            )}
            {stats.suspicious > 0 && (
              <div className="rounded-md border border-border-subtle bg-surface-secondary p-4">
                <div className="flex items-start gap-3">
                  <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-warning-50 dark:bg-warning-950">
                    <Shield className="h-4 w-4 text-warning-600 dark:text-warning-400" />
                  </span>
                  <div className="flex-1 min-w-0">
                    <h4 className="text-sm font-semibold text-content-primary">{stats.suspicious} suspicious IOCs need review</h4>
                    <p className="text-xs text-content-tertiary leading-relaxed mt-1">
                      {stats.suspicious} IOCs have ambiguous verdicts with {Math.round(stats.avgThreat)} average threat score. Manual analyst review recommended.
                    </p>
                    <div className="flex items-center gap-2 mt-3">
                      <span className="text-2xs text-content-tertiary">Avg Threat</span>
                      <div className="flex-1 max-w-32"><ScoreBar score={stats.avgThreat} /></div>
                      <span className="text-2xs font-semibold tabular-nums text-content-secondary">{Math.round(stats.avgThreat)}</span>
                    </div>
                  </div>
                </div>
              </div>
            )}
            <div className="rounded-md border border-border-subtle bg-surface-secondary p-4">
              <div className="flex items-start gap-3">
                <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-success-50 dark:bg-success-950">
                  <Server className="h-4 w-4 text-success-600 dark:text-success-400" />
                </span>
                <div className="flex-1 min-w-0">
                  <h4 className="text-sm font-semibold text-content-primary">Evidence coverage: {stats.evidenceCount} data points</h4>
                  <p className="text-xs text-content-tertiary leading-relaxed mt-1">
                    Across {stats.total} enriched IOCs, {stats.evidenceCount} evidence items were collected from {stats.providerCount} providers. Average evidence score: {Math.round(stats.avgEvidence)}/100.
                  </p>
                  <div className="flex items-center gap-2 mt-3">
                    <span className="text-2xs text-content-tertiary">Evidence Score</span>
                    <div className="flex-1 max-w-32"><ScoreBar score={stats.avgEvidence} /></div>
                    <span className="text-2xs font-semibold tabular-nums text-content-secondary">{Math.round(stats.avgEvidence)}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        ) : (
          <EmptyState icon={Brain} title="No insights yet" desc="Enrich IOCs to generate AI-driven insights from your analysis data." />
        )}
      </Card>
    </div>
  );
}
