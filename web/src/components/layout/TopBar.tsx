import { useState, useRef, useEffect } from 'react';
import { Search, Bell, Sun, Moon, Monitor, ChevronDown, User, LogOut, Settings, Command } from 'lucide-react';
import { useTheme, type Theme } from '@/lib/theme';
import { cn } from '@/lib/cn';

interface TopBarProps {
  breadcrumb: string[];
  onCommandPalette: () => void;
}

export function TopBar({ breadcrumb, onCommandPalette }: TopBarProps): JSX.Element {
  const { theme, setTheme, resolvedTheme } = useTheme();
  const [themeMenuOpen, setThemeMenuOpen] = useState(false);
  const [profileOpen, setProfileOpen] = useState(false);
  const [notifOpen, setNotifOpen] = useState(false);
  const themeRef = useRef<HTMLDivElement>(null);
  const profileRef = useRef<HTMLDivElement>(null);
  const notifRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    function handler(e: MouseEvent) {
      if (themeRef.current && !themeRef.current.contains(e.target as Node)) setThemeMenuOpen(false);
      if (profileRef.current && !profileRef.current.contains(e.target as Node)) setProfileOpen(false);
      if (notifRef.current && !notifRef.current.contains(e.target as Node)) setNotifOpen(false);
    }
    document.addEventListener('mousedown', handler);
    return () => document.removeEventListener('mousedown', handler);
  }, []);

  const themeOptions: { value: Theme; label: string; icon: typeof Sun }[] = [
    { value: 'light', label: 'Light', icon: Sun },
    { value: 'dark', label: 'Dark', icon: Moon },
    { value: 'system', label: 'System', icon: Monitor },
  ];

  return (
    <header className="flex h-14 items-center justify-between border-b border-border-subtle bg-surface-primary/80 glass px-4 gap-4">
      {/* Breadcrumb */}
      <div className="flex items-center gap-2 text-sm min-w-0 flex-1">
        {breadcrumb.map((crumb, i) => (
          <div key={i} className="flex items-center gap-2 min-w-0">
            {i > 0 && <span className="text-content-tertiary">/</span>}
            <span
              className={cn(
                'truncate',
                i === breadcrumb.length - 1
                  ? 'font-medium text-content-primary'
                  : 'text-content-tertiary',
              )}
            >
              {crumb}
            </span>
          </div>
        ))}
      </div>

      {/* Search trigger */}
      <button
        onClick={onCommandPalette}
        className="hidden md:flex items-center gap-2 h-9 w-64 rounded-md border border-border-default bg-surface-secondary px-3 text-sm text-content-tertiary hover:border-border-strong hover:bg-surface-tertiary transition-all duration-175 ease-out-expo"
      >
        <Search className="h-4 w-4" />
        <span className="flex-1 text-left">Search IOCs, providers…</span>
        <kbd className="flex items-center gap-0.5 text-2xs font-medium text-content-tertiary bg-surface-tertiary px-1.5 py-0.5 rounded border border-border-subtle">
          <Command className="h-2.5 w-2.5" />K
        </kbd>
      </button>

      {/* Right actions */}
      <div className="flex items-center gap-1.5">
        {/* Theme switcher */}
        <div ref={themeRef} className="relative">
          <button
            onClick={() => setThemeMenuOpen(!themeMenuOpen)}
            className="flex h-9 w-9 items-center justify-center rounded-md text-content-secondary hover:bg-surface-tertiary hover:text-content-primary transition-colors"
            aria-label="Toggle theme"
          >
            {resolvedTheme === 'dark' ? <Moon className="h-4.5 w-4.5" /> : <Sun className="h-4.5 w-4.5" />}
          </button>
          {themeMenuOpen && (
            <div className="absolute right-0 top-full mt-1 w-36 rounded-lg border border-border-default bg-surface-overlay shadow-lg dark:shadow-dark-lg p-1 animate-scale-in origin-top-right">
              {themeOptions.map((opt) => (
                <button
                  key={opt.value}
                  onClick={() => { setTheme(opt.value); setThemeMenuOpen(false); }}
                  className={cn(
                    'flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-sm transition-colors',
                    theme === opt.value
                      ? 'bg-accent-50 text-accent-700 dark:bg-accent-950/50 dark:text-accent-300'
                      : 'text-content-secondary hover:bg-surface-tertiary hover:text-content-primary',
                  )}
                >
                  <opt.icon className="h-4 w-4" />
                  {opt.label}
                </button>
              ))}
            </div>
          )}
        </div>

        {/* Notifications */}
        <div ref={notifRef} className="relative">
          <button
            onClick={() => setNotifOpen(!notifOpen)}
            className="relative flex h-9 w-9 items-center justify-center rounded-md text-content-secondary hover:bg-surface-tertiary hover:text-content-primary transition-colors"
            aria-label="Notifications"
          >
            <Bell className="h-4.5 w-4.5" />
            <span className="absolute top-2 right-2 h-2 w-2 rounded-full bg-danger-500 ring-2 ring-surface-primary" />
          </button>
          {notifOpen && (
            <div className="absolute right-0 top-full mt-1 w-80 rounded-lg border border-border-default bg-surface-overlay shadow-lg dark:shadow-dark-lg animate-scale-in origin-top-right">
              <div className="flex items-center justify-between border-b border-border-subtle px-4 py-3">
                <span className="text-sm font-semibold">Notifications</span>
                <span className="text-2xs text-content-tertiary bg-surface-tertiary px-1.5 py-0.5 rounded">3 new</span>
              </div>
              <div className="max-h-80 overflow-y-auto">
                {[
                  { title: 'High-threat IOC detected', desc: '8.8.8.8 flagged by 3 providers', time: '2m ago', color: 'bg-danger-500' },
                  { title: 'Provider health degraded', desc: 'abuseipdb latency > 2s', time: '15m ago', color: 'bg-warning-500' },
                  { title: 'New correlation cluster', desc: '5 domains share IP 185.220.101.1', time: '1h ago', color: 'bg-accent-500' },
                ].map((n, i) => (
                  <div key={i} className="flex gap-3 px-4 py-3 hover:bg-surface-tertiary cursor-pointer border-b border-border-subtle last:border-0">
                    <span className={cn('mt-1.5 h-2 w-2 flex-shrink-0 rounded-full', n.color)} />
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-medium text-content-primary">{n.title}</p>
                      <p className="text-xs text-content-tertiary truncate">{n.desc}</p>
                      <p className="text-2xs text-content-tertiary mt-0.5">{n.time}</p>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>

        {/* Profile */}
        <div ref={profileRef} className="relative ml-1">
          <button
            onClick={() => setProfileOpen(!profileOpen)}
            className="flex items-center gap-2 h-9 rounded-md pl-1.5 pr-2 hover:bg-surface-tertiary transition-colors"
          >
            <div className="flex h-7 w-7 items-center justify-center rounded-full bg-gradient-to-br from-accent-500 to-accent-700 text-white text-xs font-semibold">
              SA
            </div>
            <span className="hidden sm:block text-sm font-medium text-content-primary">Analyst</span>
            <ChevronDown className="h-3.5 w-3.5 text-content-tertiary" />
          </button>
          {profileOpen && (
            <div className="absolute right-0 top-full mt-1 w-56 rounded-lg border border-border-default bg-surface-overlay shadow-lg dark:shadow-dark-lg p-1 animate-scale-in origin-top-right">
              <div className="px-2.5 py-2 border-b border-border-subtle mb-1">
                <p className="text-sm font-medium">SOC Analyst</p>
                <p className="text-xs text-content-tertiary">analyst@projectt.io</p>
              </div>
              {[
                { icon: User, label: 'Profile' },
                { icon: Settings, label: 'Settings' },
              ].map((item) => (
                <button key={item.label} className="flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-sm text-content-secondary hover:bg-surface-tertiary hover:text-content-primary transition-colors">
                  <item.icon className="h-4 w-4" />
                  {item.label}
                </button>
              ))}
              <div className="my-1 border-t border-border-subtle" />
              <button className="flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-sm text-danger-600 hover:bg-danger-50 dark:hover:bg-danger-950/30 transition-colors">
                <LogOut className="h-4 w-4" />
                Sign out
              </button>
            </div>
          )}
        </div>
      </div>
    </header>
  );
}
