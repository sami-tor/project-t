import { useState, useMemo } from 'react';
import { ChevronUp, ChevronDown, Search, Download, Filter, Database, Inbox, Trash2 } from 'lucide-react';
import { Card } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Badge } from '@/components/ui/Badge';
import { VerdictBadge, ScoreBar } from '@/components/ui/Score';
import { useHistory, type StoredIOC } from '@/lib/history';

type SortKey = 'ioc_value' | 'threat_score' | 'confidence_score' | 'stored_at';
type SortDir = 'asc' | 'desc';

function timeAgo(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  const mins = Math.floor(diff / 60000);
  if (mins < 1) return 'just now';
  if (mins < 60) return `${mins}m ago`;
  const hours = Math.floor(mins / 60);
  if (hours < 24) return `${hours}h ago`;
  return `${Math.floor(hours / 24)}d ago`;
}

export function IOCsPage(): JSX.Element {
  const { items, clear, stats } = useHistory();
  const [search, setSearch] = useState('');
  const [typeFilter, setTypeFilter] = useState('all');
  const [verdictFilter, setVerdictFilter] = useState('all');
  const [sortKey, setSortKey] = useState<SortKey>('stored_at');
  const [sortDir, setSortDir] = useState<SortDir>('desc');
  const [page, setPage] = useState(0);
  const pageSize = 10;

  const filtered = useMemo(() => {
    let rows = items.filter((r) => r.ioc_value.toLowerCase().includes(search.toLowerCase()));
    if (typeFilter !== 'all') rows = rows.filter((r) => r.ioc_type === typeFilter);
    if (verdictFilter !== 'all') rows = rows.filter((r) => r.verdict === verdictFilter);
    rows.sort((a, b) => {
      const dir = sortDir === 'asc' ? 1 : -1;
      const av = a[sortKey]; const bv = b[sortKey];
      return av > bv ? dir : av < bv ? -dir : 0;
    });
    return rows;
  }, [items, search, typeFilter, verdictFilter, sortKey, sortDir]);

  const paged = filtered.slice(page * pageSize, (page + 1) * pageSize);
  const totalPages = Math.ceil(filtered.length / pageSize);

  const toggleSort = (key: SortKey) => {
    if (sortKey === key) setSortDir(sortDir === 'asc' ? 'desc' : 'asc');
    else { setSortKey(key); setSortDir('desc'); }
  };

  const SortIcon = ({ col }: { col: SortKey }) => {
    if (sortKey !== col) return <ChevronUp className="h-3 w-3 opacity-0" />;
    return sortDir === 'asc' ? <ChevronUp className="h-3 w-3" /> : <ChevronDown className="h-3 w-3" />;
  };

  const typeBadge = (type: string) => {
    const colors: Record<string, 'default' | 'info' | 'neutral' | 'success' | 'warning' | 'danger'> = {
      ipv4: 'info', ipv6: 'info', domain: 'default', url: 'warning', email: 'neutral',
      hash_md5: 'success', hash_sha1: 'success', hash_sha256: 'success',
    };
    return <Badge variant={colors[type] ?? 'neutral'} size="xs">{type}</Badge>;
  };

  const exportCSV = () => {
    const headers = ['IOC Value', 'Type', 'Verdict', 'Threat Score', 'Confidence', 'Providers', 'Enriched At'];
    const rows = filtered.map((r) => [
      r.ioc_value, r.ioc_type, r.verdict, r.threat_score, r.confidence_score,
      r.providers?.join(';') ?? '', r.stored_at,
    ]);
    const csv = [headers, ...rows].map((r) => r.map((c) => `"${c}"`).join(',')).join('\n');
    const blob = new Blob([csv], { type: 'text/csv' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url; a.download = 'projectt-iocs.csv'; a.click();
    URL.revokeObjectURL(url);
  };

  return (
    <div className="max-w-7xl mx-auto px-6 py-6 space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-bold text-content-primary">Indicators of Compromise</h1>
          <p className="text-sm text-content-tertiary mt-0.5">
            {filtered.length} IOCs from your enrichment history
            {stats.total > 0 && <span className="ml-1">· {stats.evidenceCount} evidence items</span>}
          </p>
        </div>
        <div className="flex items-center gap-2">
          {items.length > 0 && (
            <Button variant="ghost" size="sm" leftIcon={<Trash2 className="h-4 w-4" />} onClick={clear}>Clear</Button>
          )}
          <Button variant="outline" size="sm" leftIcon={<Filter className="h-4 w-4" />} disabled={items.length === 0}>Filters</Button>
          <Button variant="outline" size="sm" leftIcon={<Download className="h-4 w-4" />} onClick={exportCSV} disabled={items.length === 0}>Export</Button>
        </div>
      </div>

      {items.length === 0 ? (
        <Card padding="lg">
          <div className="flex flex-col items-center justify-center py-16 text-center">
            <div className="flex h-12 w-12 items-center justify-center rounded-full bg-surface-tertiary mb-3">
              <Inbox className="h-6 w-6 text-content-tertiary" />
            </div>
            <p className="text-sm font-medium text-content-secondary">No IOCs in your history</p>
            <p className="text-xs text-content-tertiary mt-1 max-w-sm">
              IOCs you enrich on the Enrich page will appear here automatically. This is real data from actual API calls.
            </p>
          </div>
        </Card>
      ) : (
        <>
          {/* Filters bar */}
          <Card padding="sm" className="flex flex-wrap items-center gap-3">
            <div className="flex-1 min-w-48">
              <Input
                placeholder="Search IOC value…"
                value={search}
                onChange={(e) => { setSearch(e.target.value); setPage(0); }}
                leftIcon={<Search className="h-4 w-4" />}
              />
            </div>
            <select
              value={typeFilter}
              onChange={(e) => { setTypeFilter(e.target.value); setPage(0); }}
              className="h-9 rounded-md border border-border-default bg-surface-primary text-sm px-3 text-content-primary focus:outline-none focus:ring-2 focus:ring-accent-500/30"
            >
              <option value="all">All Types</option>
              <option value="ipv4">IPv4</option>
              <option value="ipv6">IPv6</option>
              <option value="domain">Domain</option>
              <option value="url">URL</option>
              <option value="email">Email</option>
              <option value="hash_md5">MD5</option>
              <option value="hash_sha256">SHA256</option>
            </select>
            <select
              value={verdictFilter}
              onChange={(e) => { setVerdictFilter(e.target.value); setPage(0); }}
              className="h-9 rounded-md border border-border-default bg-surface-primary text-sm px-3 text-content-primary focus:outline-none focus:ring-2 focus:ring-accent-500/30"
            >
              <option value="all">All Verdicts</option>
              <option value="malicious">Malicious</option>
              <option value="suspicious">Suspicious</option>
              <option value="benign">Benign</option>
              <option value="unknown">Unknown</option>
            </select>
          </Card>

          {/* Table */}
          <Card padding="none" className="overflow-hidden">
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-border-subtle bg-surface-secondary">
                    <th className="text-left font-semibold text-content-tertiary text-xs uppercase tracking-wider px-4 py-3">
                      <button onClick={() => toggleSort('ioc_value')} className="flex items-center gap-1 hover:text-content-primary">IOC Value <SortIcon col="ioc_value" /></button>
                    </th>
                    <th className="text-left font-semibold text-content-tertiary text-xs uppercase tracking-wider px-4 py-3">Type</th>
                    <th className="text-left font-semibold text-content-tertiary text-xs uppercase tracking-wider px-4 py-3">Verdict</th>
                    <th className="text-left font-semibold text-content-tertiary text-xs uppercase tracking-wider px-4 py-3 min-w-32">
                      <button onClick={() => toggleSort('threat_score')} className="flex items-center gap-1 hover:text-content-primary">Threat <SortIcon col="threat_score" /></button>
                    </th>
                    <th className="text-left font-semibold text-content-tertiary text-xs uppercase tracking-wider px-4 py-3 min-w-32">
                      <button onClick={() => toggleSort('confidence_score')} className="flex items-center gap-1 hover:text-content-primary">Confidence <SortIcon col="confidence_score" /></button>
                    </th>
                    <th className="text-center font-semibold text-content-tertiary text-xs uppercase tracking-wider px-4 py-3">Evidence</th>
                    <th className="text-left font-semibold text-content-tertiary text-xs uppercase tracking-wider px-4 py-3">
                      <button onClick={() => toggleSort('stored_at')} className="flex items-center gap-1 hover:text-content-primary">Enriched <SortIcon col="stored_at" /></button>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {paged.map((row: StoredIOC) => (
                    <tr key={row.id} className="border-b border-border-subtle last:border-0 hover:bg-surface-secondary transition-colors cursor-pointer">
                      <td className="px-4 py-3">
                        <div className="flex items-center gap-2">
                          <Database className="h-3.5 w-3.5 text-content-tertiary flex-shrink-0" />
                          <span className="font-mono text-xs text-content-primary truncate max-w-48">{row.ioc_value}</span>
                        </div>
                      </td>
                      <td className="px-4 py-3">{typeBadge(row.ioc_type)}</td>
                      <td className="px-4 py-3"><VerdictBadge verdict={row.verdict} size="sm" /></td>
                      <td className="px-4 py-3"><ScoreBar score={row.threat_score} /></td>
                      <td className="px-4 py-3"><ScoreBar score={row.confidence_score} /></td>
                      <td className="px-4 py-3 text-center text-content-secondary tabular-nums">{row.evidence?.length ?? 0}</td>
                      <td className="px-4 py-3 text-content-tertiary text-xs">{timeAgo(row.stored_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            {/* Pagination */}
            <div className="flex items-center justify-between border-t border-border-subtle px-4 py-3">
              <p className="text-xs text-content-tertiary">
                Showing {page * pageSize + 1}–{Math.min((page + 1) * pageSize, filtered.length)} of {filtered.length}
              </p>
              <div className="flex items-center gap-1">
                <Button variant="outline" size="xs" disabled={page === 0} onClick={() => setPage(page - 1)}>Previous</Button>
                <span className="text-xs text-content-tertiary px-2">{page + 1} / {totalPages || 1}</span>
                <Button variant="outline" size="xs" disabled={page >= totalPages - 1} onClick={() => setPage(page + 1)}>Next</Button>
              </div>
            </div>
          </Card>
        </>
      )}
    </div>
  );
}
