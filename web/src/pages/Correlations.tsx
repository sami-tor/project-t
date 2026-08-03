import { GitBranch, Network, Eye, Filter, Inbox } from 'lucide-react';
import { Card } from '@/components/ui/Card';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { ScoreBar } from '@/components/ui/Score';
import { useHistory } from '@/lib/history';

export function CorrelationsPage(): JSX.Element {
  const { stats } = useHistory();

  // Group correlations by relation type
  const groupedByRelation: Record<string, typeof stats.allCorrelations> = {};
  for (const c of stats.allCorrelations) {
    (groupedByRelation[c.relation] ??= []).push(c);
  }

  // Group by IOC value to find clusters
  const iocCorrelations: Record<string, typeof stats.allCorrelations> = {};
  for (const c of stats.allCorrelations) {
    (iocCorrelations[c.ioc_value] ??= []).push(c);
  }

  return (
    <div className="max-w-7xl mx-auto px-6 py-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-bold text-content-primary">Correlations</h1>
          <p className="text-sm text-content-tertiary mt-0.5">Relationships discovered from your enrichment data</p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" leftIcon={<Filter className="h-4 w-4" />} disabled={stats.allCorrelations.length === 0}>Filter</Button>
          <Button variant="outline" size="sm" leftIcon={<Network className="h-4 w-4" />} disabled={stats.allCorrelations.length === 0}>Graph View</Button>
        </div>
      </div>

      {/* Stats row */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        {[
          { label: 'Correlated IOCs', value: Object.keys(iocCorrelations).length, icon: GitBranch, color: 'text-accent-600 dark:text-accent-400' },
          { label: 'Total Relations', value: stats.allCorrelations.length, icon: Network, color: 'text-success-600 dark:text-success-400' },
          { label: 'Relation Types', value: Object.keys(groupedByRelation).length, icon: Eye, color: 'text-warning-600 dark:text-warning-400' },
        ].map((stat) => (
          <Card key={stat.label} className="flex items-center gap-4">
            <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-surface-tertiary">
              <stat.icon className={`h-5 w-5 ${stat.color}`} />
            </div>
            <div>
              <p className="text-2xl font-bold tabular-nums text-content-primary">{stat.value}</p>
              <p className="text-xs text-content-tertiary">{stat.label}</p>
            </div>
          </Card>
        ))}
      </div>

      {stats.allCorrelations.length === 0 ? (
        <Card padding="lg">
          <div className="flex flex-col items-center justify-center py-16 text-center">
            <div className="flex h-12 w-12 items-center justify-center rounded-full bg-surface-tertiary mb-3">
              <Inbox className="h-6 w-6 text-content-tertiary" />
            </div>
            <p className="text-sm font-medium text-content-secondary">No correlations discovered yet</p>
            <p className="text-xs text-content-tertiary mt-1 max-w-sm">
              Enrich IOCs on the Enrich page to discover correlations. The correlation engine finds shared infrastructure, pivots, and relationships between indicators.
            </p>
          </div>
        </Card>
      ) : (
        <>
          {/* IOC correlation clusters */}
          <div className="space-y-3">
            <h2 className="text-sm font-semibold text-content-secondary">By IOC</h2>
            {Object.entries(iocCorrelations).map(([iocValue, correlations]) => (
              <Card key={iocValue} hover padding="md">
                <div className="flex items-start justify-between mb-3">
                  <div className="flex items-center gap-3">
                    <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-accent-50 dark:bg-accent-950">
                      <GitBranch className="h-4.5 w-4.5 text-accent-600 dark:text-accent-400" />
                    </div>
                    <div>
                      <p className="font-mono text-sm font-semibold text-content-primary">{iocValue}</p>
                      <p className="text-xs text-content-tertiary">{correlations.length} relationships discovered</p>
                    </div>
                  </div>
                </div>
                <div className="space-y-2">
                  {correlations.map((c, i) => (
                    <div key={i} className="flex items-center gap-3 rounded-md border border-border-subtle p-2.5">
                      <Badge variant="info" size="xs">{c.kind}</Badge>
                      <span className="font-mono text-xs text-content-primary flex-1 truncate">{c.value}</span>
                      <span className="text-xs text-content-tertiary">{c.relation}</span>
                      <div className="w-24"><ScoreBar score={c.confidence * 100} /></div>
                    </div>
                  ))}
                </div>
              </Card>
            ))}
          </div>

          {/* By relation type */}
          <div className="space-y-3">
            <h2 className="text-sm font-semibold text-content-secondary">By Relation Type</h2>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {Object.entries(groupedByRelation).map(([relation, correlations]) => (
                <Card key={relation} padding="md">
                  <div className="flex items-center justify-between mb-3">
                    <p className="text-sm font-semibold text-content-primary capitalize">{relation.replace(/_/g, ' ')}</p>
                    <Badge variant="neutral" size="sm">{correlations.length}</Badge>
                  </div>
                  <div className="space-y-1.5">
                    {correlations.slice(0, 5).map((c, i) => (
                      <div key={i} className="flex items-center gap-2 text-xs">
                        <span className="font-mono text-content-secondary truncate flex-1">{c.ioc_value}</span>
                        <span className="text-content-tertiary">→</span>
                        <span className="font-mono text-content-secondary truncate flex-1">{c.value}</span>
                      </div>
                    ))}
                    {correlations.length > 5 && <p className="text-2xs text-content-tertiary">+{correlations.length - 5} more</p>}
                  </div>
                </Card>
              ))}
            </div>
          </div>
        </>
      )}
    </div>
  );
}
