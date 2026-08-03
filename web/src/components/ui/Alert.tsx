import type { ReactNode } from 'react';
import { AlertTriangle, CheckCircle2, Info, XCircle, X } from 'lucide-react';
import { cn } from '@/lib/cn';

type AlertVariant = 'info' | 'success' | 'warning' | 'danger';

interface AlertProps {
  variant?: AlertVariant;
  title?: string;
  children: ReactNode;
  onClose?: () => void;
  className?: string;
}

const config = {
  info: { icon: Info, bg: 'bg-accent-50 dark:bg-accent-950/50', border: 'border-accent-200 dark:border-accent-900', text: 'text-accent-700 dark:text-accent-300', iconColor: 'text-accent-500' },
  success: { icon: CheckCircle2, bg: 'bg-success-50 dark:bg-success-950/50', border: 'border-success-100 dark:border-success-900', text: 'text-success-700 dark:text-success-300', iconColor: 'text-success-500' },
  warning: { icon: AlertTriangle, bg: 'bg-warning-50 dark:bg-warning-950/50', border: 'border-warning-100 dark:border-warning-900', text: 'text-warning-700 dark:text-warning-300', iconColor: 'text-warning-500' },
  danger: { icon: XCircle, bg: 'bg-danger-50 dark:bg-danger-950/50', border: 'border-danger-100 dark:border-danger-900', text: 'text-danger-700 dark:text-danger-300', iconColor: 'text-danger-500' },
};

export function Alert({ variant = 'info', title, children, onClose, className }: AlertProps): JSX.Element {
  const { icon: Icon, bg, border, text, iconColor } = config[variant];
  return (
    <div className={cn('flex items-start gap-3 rounded-lg border p-4', bg, border, text, className)}>
      <Icon className={cn('h-5 w-5 flex-shrink-0 mt-0.5', iconColor)} />
      <div className="flex-1 min-w-0">
        {title && <p className="text-sm font-semibold mb-0.5">{title}</p>}
        <div className="text-sm opacity-90">{children}</div>
      </div>
      {onClose && (
        <button onClick={onClose} className="flex-shrink-0 rounded-md p-1 hover:bg-black/5 dark:hover:bg-white/10 transition-colors">
          <X className="h-4 w-4" />
        </button>
      )}
    </div>
  );
}
