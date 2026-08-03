import type { HTMLAttributes, ReactNode } from 'react';
import { cn } from '@/lib/cn';

interface CardProps extends HTMLAttributes<HTMLDivElement> {
  hover?: boolean;
  padding?: 'none' | 'sm' | 'md' | 'lg';
}

const paddingMap = {
  none: '',
  sm: 'p-4',
  md: 'p-5',
  lg: 'p-6',
};

export function Card({ className, hover, padding = 'md', children, ...props }: CardProps): JSX.Element {
  return (
    <div
      className={cn(
        'rounded-lg border border-border-subtle bg-surface-card',
        'shadow-xs dark:shadow-dark-xs',
        'transition-all duration-200 ease-out-expo',
        hover && 'hover:shadow-md dark:hover:shadow-dark-md hover:border-border-default cursor-pointer',
        paddingMap[padding],
        className,
      )}
      {...props}
    >
      {children}
    </div>
  );
}

export function CardHeader({ className, children, ...props }: HTMLAttributes<HTMLDivElement>): JSX.Element {
  return (
    <div className={cn('flex items-center justify-between mb-4', className)} {...props}>
      {children}
    </div>
  );
}

export function CardTitle({ className, children }: { className?: string; children: ReactNode }): JSX.Element {
  return <h3 className={cn('text-sm font-semibold text-content-primary', className)}>{children}</h3>;
}

export function CardDescription({ className, children }: { className?: string; children: ReactNode }): JSX.Element {
  return <p className={cn('text-xs text-content-tertiary mt-0.5', className)}>{children}</p>;
}
