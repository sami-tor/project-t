import { forwardRef, type InputHTMLAttributes, type ReactNode } from 'react';
import { cn } from '@/lib/cn';

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  leftIcon?: ReactNode;
  rightIcon?: ReactNode;
  error?: boolean;
}

export const Input = forwardRef<HTMLInputElement, InputProps>(
  ({ className, leftIcon, rightIcon, error, ...props }, ref) => (
    <div className="relative flex items-center">
      {leftIcon && (
        <span className="pointer-events-none absolute left-3 flex items-center text-content-tertiary">
          {leftIcon}
        </span>
      )}
      <input
        ref={ref}
        className={cn(
          'w-full h-9 rounded-md border bg-surface-primary text-sm text-content-primary',
          'placeholder:text-content-tertiary',
          'transition-all duration-175 ease-out-expo',
          'focus:outline-none focus:ring-2 focus:ring-accent-500/30 focus:border-accent-500',
          'disabled:opacity-50 disabled:cursor-not-allowed',
          error
            ? 'border-danger-500 focus:ring-danger-500/30 focus:border-danger-500'
            : 'border-border-default hover:border-border-strong',
          leftIcon ? 'pl-9' : 'pl-3.5',
          rightIcon ? 'pr-9' : 'pr-3.5',
          className,
        )}
        {...props}
      />
      {rightIcon && (
        <span className="absolute right-3 flex items-center text-content-tertiary">{rightIcon}</span>
      )}
    </div>
  ),
);
Input.displayName = 'Input';
