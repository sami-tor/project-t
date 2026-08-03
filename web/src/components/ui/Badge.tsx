import type { ReactNode } from 'react';
import { cn } from '@/lib/cn';

type BadgeVariant = 'default' | 'success' | 'warning' | 'danger' | 'info' | 'neutral';
type BadgeSize = 'xs' | 'sm';

interface BadgeProps {
  variant?: BadgeVariant;
  size?: BadgeSize;
  children: ReactNode;
  className?: string;
  dot?: boolean;
}

const variants: Record<BadgeVariant, string> = {
  default: 'bg-accent-50 text-accent-700 border-accent-200 dark:bg-accent-950 dark:text-accent-300 dark:border-accent-900',
  success: 'bg-success-50 text-success-700 border-success-100 dark:bg-success-950 dark:text-success-300 dark:border-success-900',
  warning: 'bg-warning-50 text-warning-700 border-warning-100 dark:bg-warning-950 dark:text-warning-300 dark:border-warning-900',
  danger: 'bg-danger-50 text-danger-700 border-danger-100 dark:bg-danger-950 dark:text-danger-300 dark:border-danger-900',
  info: 'bg-surface-tertiary text-content-secondary border-border-default',
  neutral: 'bg-surface-secondary text-content-tertiary border-border-subtle',
};

const dotColors: Record<BadgeVariant, string> = {
  default: 'bg-accent-500',
  success: 'bg-success-500',
  warning: 'bg-warning-500',
  danger: 'bg-danger-500',
  info: 'bg-content-tertiary',
  neutral: 'bg-content-tertiary',
};

const sizes: Record<BadgeSize, string> = {
  xs: 'h-5 px-2 text-2xs gap-1',
  sm: 'h-6 px-2.5 text-xs gap-1.5',
};

export function Badge({ variant = 'default', size = 'sm', children, className, dot }: BadgeProps): JSX.Element {
  return (
    <span
      className={cn(
        'inline-flex items-center font-medium rounded-full border whitespace-nowrap',
        variants[variant],
        sizes[size],
        className,
      )}
    >
      {dot && <span className={cn('h-1.5 w-1.5 rounded-full', dotColors[variant])} />}
      {children}
    </span>
  );
}
