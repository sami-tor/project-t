import { FileText, Download, Clock, FileCode, FileSpreadsheet, Inbox, CheckCircle2 } from 'lucide-react';
import { Card, CardTitle, CardDescription } from '@/components/ui/Card';
import { Badge } from '@/components/ui/Badge';
import { useHistory } from '@/lib/history';

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString('en', { year: 'numeric', month: 'short', day: 'numeric' });
}

export function ReportsPage(): JSX.Element {
  const { items, stats } = useHistory();

  const generateCSV = () => {
    const headers = ['IOC Value', 'Type', 'Verdict', 'Threat Score', 'Confidence', 'Reputation', 'Evidence Score', 'Providers', 'Enriched At'];
    const rows = items.map((r) => [
      r.ioc_value, r.ioc_type, r.verdict, r.threat_score, r.confidence_score,
      r.reputation_score, r.evidence_score, r.providers?.join(';') ?? '', r.stored_at,
    ]);
    const csv = [headers, ...rows].map((r) => r.map((c) => `"${c}"`).join(',')).join('\n');
    const blob = new Blob([csv], { type: 'text/csv' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url; a.download = `projectt-ioc-export-${Date.now()}.csv`; a.click();
    URL.revokeObjectURL(url);
  };

  const generateJSON = () => {
    const blob = new Blob([JSON.stringify(items, null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url; a.download = `projectt-export-${Date.now()}.json`; a.click();
    URL.revokeObjectURL(url);
  };

  const generateSummary = () => {
    const summary = {
      generated_at: new Date().toISOString(),
      total_iocs: stats.total,
      verdicts: { malicious: stats.malicious, suspicious: stats.suspicious, benign: stats.benign, unknown: stats.unknown },
      average_scores: { threat: Math.round(stats.avgThreat), confidence: Math.round(stats.avgConfidence), reputation: Math.round(stats.avgReputation), evidence: Math.round(stats.avgEvidence) },
      evidence_items: stats.evidenceCount,
      providers: stats.providerCount,
      correlations: stats.allCorrelations.length,
      type_distribution: stats.typeCounts,
      top_threats: stats.topThreats.map((t) => ({ value: t.ioc_value, type: t.ioc_type, verdict: t.verdict, threat_score: t.threat_score })),
    };
    const blob = new Blob([JSON.stringify(summary, null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url; a.download = `projectt-summary-${Date.now()}.json`; a.click();
    URL.revokeObjectURL(url);
  };

  const exportCards = [
    { title: 'IOC Export (CSV)', desc: `${items.length} indicators as CSV`, icon: FileSpreadsheet, color: 'text-accent-600 dark:text-accent-400', action: generateCSV, disabled: items.length === 0 },
    { title: 'Full Export (JSON)', desc: 'Complete enrichment data as JSON', icon: FileCode, color: 'text-success-600 dark:text-success-400', action: generateJSON, disabled: items.length === 0 },
    { title: 'Executive Summary', desc: 'Aggregated stats and top threats', icon: CheckCircle2, color: 'text-warning-600 dark:text-warning-400', action: generateSummary, disabled: stats.total === 0 },
  ];

  // Build report list from real data
  const reports = items.length > 0 ? [
    { id: 'latest', title: `Threat Report — ${stats.malicious + stats.suspicious} Active Threats`, type: 'threat_report', format: 'JSON', status: 'ready' as const, iocs: stats.total, created: items[0]?.stored_at ?? new Date().toISOString(), author: 'AI Orchestrator' },
    { id: 'summary', title: 'Platform Summary Report', type: 'summary', format: 'JSON', status: 'ready' as const, iocs: stats.total, created: items[0]?.stored_at ?? new Date().toISOString(), author: 'System' },
    { id: 'export', title: 'IOC Export Bundle', type: 'export', format: 'CSV', status: 'ready' as const, iocs: items.length, created: items[0]?.stored_at ?? new Date().toISOString(), author: 'SOC Analyst' },
  ] : [];

  const formatIcons: Record<string, typeof FileText> = {
    JSON: FileCode, CSV: FileSpreadsheet, HTML: FileText,
  };

  return (
    <div className="max-w-7xl mx-auto px-6 py-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-bold text-content-primary">Reports</h1>
          <p className="text-sm text-content-tertiary mt-0.5">Generate and download reports from your enrichment data</p>
        </div>
      </div>

      {/* Quick generate cards */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        {exportCards.map((card) => (
          <Card key={card.title} hover className="cursor-pointer" >
            <button onClick={card.action} disabled={card.disabled} className="w-full text-left disabled:cursor-not-allowed disabled:opacity-50">
              <div className="flex items-center gap-3 mb-2">
                <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-surface-tertiary">
                  <card.icon className={card.color + ' h-4.5 w-4.5'} />
                </div>
                <p className="text-sm font-semibold text-content-primary">{card.title}</p>
              </div>
              <p className="text-xs text-content-tertiary">{card.desc}</p>
              <div className="mt-3 flex items-center gap-1 text-xs font-medium text-accent-600 dark:text-accent-400">
                <Download className="h-3 w-3" />
                Download
              </div>
            </button>
          </Card>
        ))}
      </div>

      {/* Reports list */}
      {reports.length > 0 ? (
        <Card padding="none" className="overflow-hidden">
          <div className="border-b border-border-subtle px-5 py-4">
            <CardTitle>Generated Reports</CardTitle>
            <CardDescription>{reports.length} reports from your enrichment data</CardDescription>
          </div>
          <div className="divide-y divide-border-subtle">
            {reports.map((report) => {
              const FormatIcon = formatIcons[report.format] ?? FileText;
              return (
                <div key={report.id} className="flex items-center gap-4 px-5 py-3.5 hover:bg-surface-secondary transition-colors">
                  <div className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-lg bg-surface-tertiary">
                    <FormatIcon className="h-4.5 w-4.5 text-content-secondary" />
                  </div>
                  <div className="flex-1 min-w-0">
                    <p className="text-sm font-medium text-content-primary truncate">{report.title}</p>
                    <div className="flex items-center gap-3 mt-0.5">
                      <span className="text-xs text-content-tertiary">{report.author}</span>
                      <span className="text-xs text-content-tertiary flex items-center gap-1"><Clock className="h-3 w-3" />{formatDate(report.created)}</span>
                      <span className="text-xs text-content-tertiary">{report.iocs} IOCs</span>
                    </div>
                  </div>
                  <Badge variant="neutral" size="xs">{report.format}</Badge>
                  <Badge variant="success" size="xs" dot>Ready</Badge>
                </div>
              );
            })}
          </div>
        </Card>
      ) : (
        <Card padding="lg">
          <div className="flex flex-col items-center justify-center py-16 text-center">
            <div className="flex h-12 w-12 items-center justify-center rounded-full bg-surface-tertiary mb-3">
              <Inbox className="h-6 w-6 text-content-tertiary" />
            </div>
            <p className="text-sm font-medium text-content-secondary">No reports available</p>
            <p className="text-xs text-content-tertiary mt-1 max-w-sm">
              Enrich IOCs on the Enrich page to generate reports. Reports are built from your real enrichment data — threat summaries, IOC exports, and executive overviews.
            </p>
          </div>
        </Card>
      )}

      {/* Stats summary card */}
      {stats.total > 0 && (
        <Card padding="lg">
          <CardTitle>Report Statistics</CardTitle>
          <CardDescription>Summary of data available for reporting</CardDescription>
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mt-4">
            {[
              { label: 'Total IOCs', value: stats.total },
              { label: 'Evidence Items', value: stats.evidenceCount },
              { label: 'Correlations', value: stats.allCorrelations.length },
              { label: 'Providers Used', value: stats.providerCount },
            ].map((s) => (
              <div key={s.label} className="rounded-lg border border-border-subtle p-3">
                <p className="text-2xl font-bold tabular-nums text-content-primary">{s.value}</p>
                <p className="text-xs text-content-tertiary mt-0.5">{s.label}</p>
              </div>
            ))}
          </div>
        </Card>
      )}
    </div>
  );
}
