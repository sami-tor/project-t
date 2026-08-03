import { useQuery } from '@tanstack/react-query';
import { Plug, Activity, Globe, Zap } from 'lucide-react';
import { Card, CardHeader, CardTitle, CardDescription } from '@/components/ui/Card';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { SkeletonCard } from '@/components/ui/Skeleton';
import { api, type ProviderInfo } from '@/lib/api';
import { cn } from '@/lib/cn';

export function ProvidersPage(): JSX.Element {
  const { data, isLoading } = useQuery({
    queryKey: ['providers'],
    queryFn: api.listProviders,
  });

  return (
    <div className="max-w-7xl mx-auto px-6 py-6 space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-bold text-content-primary">Providers</h1>
          <p className="text-sm text-content-tertiary mt-0.5">
            {data?.count ?? '—'} intelligence providers registered
          </p>
        </div>
        <Button variant="primary" size="sm" leftIcon={<Plug className="h-4 w-4" />}>Register Provider</Button>
      </div>

      {/* Provider cards */}
      {isLoading ? (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {Array.from({ length: 3 }).map((_, i) => <SkeletonCard key={i} />)}
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {data?.providers.map((p) => <ProviderCard key={p.id} provider={p} />)}
        </div>
      )}

      {/* Capability matrix */}
      <Card>
        <CardHeader>
          <div>
            <CardTitle>Capability Matrix</CardTitle>
            <CardDescription>IOC types × operations supported by each provider</CardDescription>
          </div>
        </CardHeader>
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-border-subtle">
                <th className="text-left font-semibold text-content-tertiary text-xs uppercase tracking-wider px-4 py-3">Provider</th>
                <th className="text-left font-semibold text-content-tertiary text-xs uppercase tracking-wider px-4 py-3">Types</th>
                <th className="text-left font-semibold text-content-tertiary text-xs uppercase tracking-wider px-4 py-3">Operations</th>
                <th className="text-right font-semibold text-content-tertiary text-xs uppercase tracking-wider px-4 py-3">Rate Limit</th>
              </tr>
            </thead>
            <tbody>
              {data?.providers.map((p) => (
                <tr key={p.id} className="border-b border-border-subtle last:border-0 hover:bg-surface-secondary transition-colors">
                  <td className="px-4 py-3 font-medium text-content-primary">{p.id}</td>
                  <td className="px-4 py-3">
                    <div className="flex flex-wrap gap-1">
                      {p.supported_types.map((t) => <Badge key={t} variant="info" size="xs">{t}</Badge>)}
                    </div>
                  </td>
                  <td className="px-4 py-3">
                    <div className="flex flex-wrap gap-1">
                      {p.operations.map((o) => <Badge key={o} variant="neutral" size="xs">{o}</Badge>)}
                    </div>
                  </td>
                  <td className="px-4 py-3 text-right tabular-nums text-content-secondary">{p.rate_limit_rps} rps</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Card>
    </div>
  );
}

function ProviderCard({ provider }: { provider: ProviderInfo }): JSX.Element {
  const isMock = provider.id === 'mock';
  return (
    <Card hover className="space-y-4">
      <div className="flex items-start justify-between">
        <div className="flex items-center gap-3">
          <div className={cn(
            'flex h-10 w-10 items-center justify-center rounded-lg',
            isMock ? 'bg-accent-50 dark:bg-accent-950' : 'bg-surface-tertiary',
          )}>
            <Globe className={cn('h-5 w-5', isMock ? 'text-accent-600 dark:text-accent-400' : 'text-content-secondary')} />
          </div>
          <div>
            <p className="text-sm font-semibold text-content-primary">{provider.id}</p>
            <p className="text-xs text-content-tertiary">v{provider.version}</p>
          </div>
        </div>
        <Badge variant="success" size="xs" dot>Healthy</Badge>
      </div>

      <div className="space-y-2">
        <div>
          <p className="text-2xs font-semibold uppercase tracking-wider text-content-tertiary mb-1.5">Supported Types</p>
          <div className="flex flex-wrap gap-1">
            {provider.supported_types.map((t) => <Badge key={t} variant="info" size="xs">{t}</Badge>)}
          </div>
        </div>
        <div>
          <p className="text-2xs font-semibold uppercase tracking-wider text-content-tertiary mb-1.5">Operations</p>
          <div className="flex flex-wrap gap-1">
            {provider.operations.map((o) => <Badge key={o} variant="neutral" size="xs">{o}</Badge>)}
          </div>
        </div>
      </div>

      <div className="flex items-center justify-between border-t border-border-subtle pt-3">
        <div className="flex items-center gap-3 text-xs text-content-tertiary">
          <span className="flex items-center gap-1"><Zap className="h-3 w-3" />{provider.rate_limit_rps} rps</span>
          <span className="flex items-center gap-1"><Activity className="h-3 w-3" />99.9%</span>
        </div>
        <Button variant="ghost" size="xs">Details</Button>
      </div>
    </Card>
  );
}
