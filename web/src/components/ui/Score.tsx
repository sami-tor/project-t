import { cn } from '@/lib/cn';
import { Shield, ShieldAlert, ShieldCheck, ShieldX, ShieldQuestion } from 'lucide-react';

type Verdict = 'benign' | 'suspicious' | 'malicious' | 'unknown';

interface VerdictBadgeProps {
  verdict: string;
  size?: 'sm' | 'md' | 'lg';
  showIcon?: boolean;
}

const verdictConfig: Record<Verdict, { icon: typeof Shield; color: string; bg: string; border: string; label: string }> = {
  benign: { icon: ShieldCheck, color: 'text-success-700 dark:text-success-400', bg: 'bg-success-50 dark:bg-success-950/50', border: 'border-success-200 dark:border-success-900', label: 'Benign' },
  suspicious: { icon: ShieldAlert, color: 'text-warning-700 dark:text-warning-400', bg: 'bg-warning-50 dark:bg-warning-950/50', border: 'border-warning-200 dark:border-warning-900', label: 'Suspicious' },
  malicious: { icon: ShieldX, color: 'text-danger-700 dark:text-danger-400', bg: 'bg-danger-50 dark:bg-danger-950/50', border: 'border-danger-200 dark:border-danger-900', label: 'Malicious' },
  unknown: { icon: ShieldQuestion, color: 'text-content-tertiary', bg: 'bg-surface-tertiary', border: 'border-border-default', label: 'Unknown' },
};

export function VerdictBadge({ verdict, size = 'md', showIcon = true }: VerdictBadgeProps): JSX.Element {
  const config = verdictConfig[verdict as Verdict] ?? verdictConfig.unknown;
  const Icon = config.icon;
  const sizeClasses = {
    sm: 'h-5 px-2 text-2xs gap-1',
    md: 'h-6 px-2.5 text-xs gap-1.5',
    lg: 'h-8 px-3 text-sm gap-2',
  };
  const iconSizes = { sm: 'h-3 w-3', md: 'h-3.5 w-3.5', lg: 'h-4 w-4' };

  return (
    <span
      className={cn(
        'inline-flex items-center font-semibold rounded-full border whitespace-nowrap',
        config.color,
        config.bg,
        config.border,
        sizeClasses[size],
      )}
    >
      {showIcon && <Icon className={iconSizes[size]} />}
      {config.label}
    </span>
  );
}

interface ScoreRingProps {
  score: number;
  max?: number;
  size?: number;
  label?: string;
}

export function ScoreRing({ score, max = 100, size = 64, label }: ScoreRingProps): JSX.Element {
  const radius = (size - 8) / 2;
  const circumference = 2 * Math.PI * radius;
  const percentage = Math.min(Math.max(score / max, 0), 1);
  const offset = circumference * (1 - percentage);
  const color = score >= 70 ? 'text-danger-500' : score >= 40 ? 'text-warning-500' : score >= 20 ? 'text-accent-500' : 'text-success-500';

  return (
    <div className="relative inline-flex items-center justify-center" style={{ width: size, height: size }}>
      <svg width={size} height={size} className="-rotate-90">
        <circle
          cx={size / 2}
          cy={size / 2}
          r={radius}
          fill="none"
          strokeWidth="4"
          className="stroke-border-subtle"
        />
        <circle
          cx={size / 2}
          cy={size / 2}
          r={radius}
          fill="none"
          strokeWidth="4"
          strokeLinecap="round"
          strokeDasharray={circumference}
          strokeDashoffset={offset}
          className={cn(color, 'transition-all duration-500 ease-out-expo')}
          stroke="currentColor"
        />
      </svg>
      <div className="absolute inset-0 flex flex-col items-center justify-center">
        <span className={cn('text-sm font-bold tabular-nums', color)}>{Math.round(score)}</span>
        {label && <span className="text-2xs text-content-tertiary">{label}</span>}
      </div>
    </div>
  );
}

interface ScoreBarProps {
  score: number;
  max?: number;
  label?: string;
  className?: string;
}

export function ScoreBar({ score, max = 100, label, className }: ScoreBarProps): JSX.Element {
  const percentage = Math.min(Math.max((score / max) * 100, 0), 100);
  const color = score >= 70 ? 'bg-danger-500' : score >= 40 ? 'bg-warning-500' : score >= 20 ? 'bg-accent-500' : 'bg-success-500';

  return (
    <div className={cn('w-full', className)}>
      {label && (
        <div className="flex items-center justify-between mb-1.5">
          <span className="text-xs text-content-tertiary">{label}</span>
          <span className="text-xs font-semibold tabular-nums text-content-secondary">{Math.round(score)}</span>
        </div>
      )}
      <div className="h-1.5 w-full rounded-full bg-surface-tertiary overflow-hidden">
        <div
          className={cn('h-full rounded-full transition-all duration-500 ease-out-expo', color)}
          style={{ width: `${percentage}%` }}
        />
      </div>
    </div>
  );
}
