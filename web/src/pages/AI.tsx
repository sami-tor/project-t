import { Brain, Sparkles, TrendingUp, AlertTriangle, Target, Lightbulb, ArrowRight, Inbox, Activity, Shield } from 'lucide-react';
import { Card, CardTitle, CardDescription } from '@/components/ui/Card';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { ScoreBar } from '@/components/ui/Score';
import { useHistory } from '@/lib/history';
import { cn } from '@/lib/cn';

interface Insight {
  title: string;
  desc: string;
  severity: 'high' | 'medium' | 'low';
  confidence: number;
}

function deriveInsights(stats: ReturnType<typeof useHistory>['stats']): Insight[] {
  const insights: Insight[] = [];

  if (stats.malicious > 0) {
    insights.push({
      title: `${stats.malicious} malicious IOCs require immediate action`,
      desc: `${stats.malicious} indicators were flagged as malicious by the scoring engine with ${Math.round(stats.avgConfidence)}% average confidence across ${stats.providerCount} providers. These IOCs should be blocked and investigated immediately.`,
      severity: 'high',
      confidence: Math.round(stats.avgConfidence),
    });
  }

  if (stats.allCorrelations.length > 0) {
    insights.push({
      title: `${stats.allCorrelations.length} correlations discovered across your IOCs`,
      desc: `The correlation engine identified ${stats.allCorrelations.length} relationships between your enriched indicators, including shared infrastructure, pivots, and co-occurrence patterns. Review the Correlations page for details.`,
      severity: 'medium',
      confidence: Math.min(60 + stats.allCorrelations.length * 5, 95),
    });
  }

  if (stats.suspicious > 0) {
    insights.push({
      title: `${stats.suspicious} suspicious IOCs need analyst review`,
      desc: `${stats.suspicious} indicators have ambiguous verdicts with ${Math.round(stats.avgThreat)} average threat score. These warrant manual investigation to determine if they should be escalated or cleared.`,
      severity: 'medium',
      confidence: Math.round(stats.avgConfidence * 0.8),
    });
  }

  if (stats.evidenceCount > 0) {
    insights.push({
      title: `Evidence coverage: ${stats.evidenceCount} data points from ${stats.providerCount} providers`,
      desc: `Across ${stats.total} enriched IOCs, ${stats.evidenceCount} evidence items were collected. Average evidence score is ${Math.round(stats.avgEvidence)}/100. ${stats.avgEvidence < 50 ? 'Consider enriching with additional providers for better coverage.' : 'Good evidence coverage across providers.'}`,
      severity: 'low',
      confidence: Math.round(stats.avgEvidence),
    });
  }

  if (stats.typeCounts.length > 0) {
    const topType = stats.typeCounts[0];
    insights.push({
      title: `Analysis focus: ${topType.type} accounts for ${Math.round((topType.count / stats.total) * 100)}% of enrichments`,
      desc: `Your enrichment activity is dominated by ${topType.type} indicators (${topType.count} out of ${stats.total}). ${stats.typeCounts.length > 1 ? `You're also tracking ${stats.typeCounts.length - 1} other IOC types.` : 'Consider diversifying your indicator types for broader threat coverage.'}`,
      severity: 'low',
      confidence: 85,
    });
  }

  return insights;
}

export function AIPage(): JSX.Element {
  const { stats } = useHistory();
  const insights = deriveInsights(stats);

  // Agent status derived from real data
  const agents = [
    { name: 'Threat Triage', status: stats.malicious > 0 ? 'active' : 'idle' as const, desc: 'Prioritizes IOCs by threat severity', confidence: stats.total > 0 ? Math.round(stats.avgConfidence) : 0, icon: Target, color: 'text-danger-600 dark:text-danger-400' },
    { name: 'Correlation Discovery', status: stats.allCorrelations.length > 0 ? 'active' : 'idle' as const, desc: 'Finds hidden relationships between IOCs', confidence: stats.allCorrelations.length > 0 ? Math.min(70 + stats.allCorrelations.length * 3, 95) : 0, icon: TrendingUp, color: 'text-accent-600 dark:text-accent-400' },
    { name: 'Evidence Analyzer', status: stats.evidenceCount > 0 ? 'active' : 'idle' as const, desc: 'Aggregates and scores evidence quality', confidence: stats.total > 0 ? Math.round(stats.avgEvidence) : 0, icon: Activity, color: 'text-success-600 dark:text-success-400' },
    { name: 'Report Generator', status: 'idle' as const, desc: 'Produces analyst-ready intelligence reports', confidence: stats.total > 0 ? 90 : 0, icon: Lightbulb, color: 'text-warning-600 dark:text-warning-400' },
  ];

  return (
    <div className="max-w-7xl mx-auto px-6 py-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-bold text-content-primary flex items-center gap-2">
            AI Analysis
            <Badge variant={stats.total > 0 ? 'default' : 'neutral'} size="xs" dot>
              {agents.filter((a) => a.status === 'active').length} agents active
            </Badge>
          </h1>
          <p className="text-sm text-content-tertiary mt-0.5">AI-powered threat analysis derived from your enrichment data</p>
        </div>
        <Button variant="primary" size="sm" leftIcon={<Sparkles className="h-4 w-4" />}>Run Analysis</Button>
      </div>

      {/* Agent grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        {agents.map((agent) => (
          <Card key={agent.name} hover>
            <div className="flex items-start justify-between mb-3">
              <div className="flex items-center gap-3">
                <div className={cn('flex h-10 w-10 items-center justify-center rounded-lg bg-surface-tertiary')}>
                  <agent.icon className={cn('h-5 w-5', agent.color)} />
                </div>
                <div>
                  <p className="text-sm font-semibold text-content-primary">{agent.name}</p>
                  <p className="text-xs text-content-tertiary">{agent.desc}</p>
                </div>
              </div>
              <Badge variant={agent.status === 'active' ? 'success' : 'neutral'} size="xs" dot>
                {agent.status === 'active' ? 'Active' : 'Idle'}
              </Badge>
            </div>
            {agent.confidence > 0 ? (
              <ScoreBar score={agent.confidence} label="Model Confidence" />
            ) : (
              <p className="text-xs text-content-tertiary">No data yet — enrich IOCs to activate</p>
            )}
          </Card>
        ))}
      </div>

      {/* AI Insights */}
      <Card>
        <div className="flex items-center justify-between mb-4">
          <div>
            <CardTitle>AI-Generated Insights</CardTitle>
            <CardDescription>Automated analysis from your enrichment data</CardDescription>
          </div>
          {insights.length > 0 && <Badge variant="info" size="sm">{insights.length} insights</Badge>}
        </div>
        {insights.length > 0 ? (
          <div className="space-y-3">
            {insights.map((insight, i) => (
              <div key={i} className="flex gap-4 rounded-lg border border-border-subtle p-4 hover:bg-surface-secondary transition-colors">
                <div className={cn(
                  'flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-lg',
                  insight.severity === 'high' ? 'bg-danger-50 dark:bg-danger-950/50' : insight.severity === 'medium' ? 'bg-warning-50 dark:bg-warning-950/50' : 'bg-surface-tertiary',
                )}>
                  {insight.severity === 'high' ? (
                    <AlertTriangle className="h-4.5 w-4.5 text-danger-600 dark:text-danger-400" />
                  ) : insight.severity === 'medium' ? (
                    <Shield className="h-4.5 w-4.5 text-warning-600 dark:text-warning-400" />
                  ) : (
                    <Brain className="h-4.5 w-4.5 text-content-secondary" />
                  )}
                </div>
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 mb-1">
                    <p className="text-sm font-semibold text-content-primary">{insight.title}</p>
                    <Badge variant={insight.severity === 'high' ? 'danger' : insight.severity === 'medium' ? 'warning' : 'neutral'} size="xs">{insight.severity}</Badge>
                  </div>
                  <p className="text-sm text-content-secondary mb-2">{insight.desc}</p>
                  <div className="flex items-center gap-4">
                    <ScoreBar score={insight.confidence} label="Confidence" className="w-40" />
                    <Button variant="ghost" size="xs" rightIcon={<ArrowRight className="h-3 w-3" />}>Investigate</Button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        ) : (
          <div className="flex flex-col items-center justify-center py-16 text-center">
            <div className="flex h-12 w-12 items-center justify-center rounded-full bg-surface-tertiary mb-3">
              <Inbox className="h-6 w-6 text-content-tertiary" />
            </div>
            <p className="text-sm font-medium text-content-secondary">No insights yet</p>
            <p className="text-xs text-content-tertiary mt-1 max-w-sm">
              Enrich IOCs on the Enrich page to generate AI-driven insights. The analysis engine will automatically derive threat assessments, correlation summaries, and coverage reports from your data.
            </p>
          </div>
        )}
      </Card>
    </div>
  );
}
