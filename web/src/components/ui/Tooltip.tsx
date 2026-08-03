import type { ReactNode } from 'react';
import { cn } from '@/lib/cn';

type TooltipProps = {
  content: ReactNode;
  children: ReactNode;
  side?: 'top' | 'bottom' | 'left' | 'right';
  className?: string;
};

const sideClasses = {
  top: 'bottom-full left-1/2 -translate-x-1/2 mb-2',
  bottom: 'top-full left-1/2 -translate-x-1/2 mt-2',
  left: 'right-full top-1/2 -translate-y-1/2 mr-2',
  right: 'left-full top-1/2 -translate-y-1/2 ml-2',
};

export function Tooltip({ content, children, side = 'top', className }: TooltipProps): JSX.Element {
  return (
    <span className="relative inline-flex group">
      {children}
      <span
        role="tooltip"
        className={cn(
          'pointer-events-none absolute z-50 whitespace-nowrap rounded-md px-2.5 py-1.5',
          'bg-content-primary text-content-inverse text-xs font-medium',
          'opacity-0 scale-95 transition-all duration-175 ease-out-expo',
          'group-hover:opacity-100 group-hover:scale-100',
          sideClasses[side],
          className,
        )}
      >
        {content}
      </span>
    </span>
  );
}
