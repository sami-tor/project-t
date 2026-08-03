import { useState, useEffect, useRef } from 'react';
import { Search, ArrowRight, LayoutDashboard, Database, Plug, Settings, Brain, FileText, GitBranch } from 'lucide-react';
import { cn } from '@/lib/cn';

interface CommandPaletteProps {
  open: boolean;
  onClose: () => void;
  onNavigate: (path: string) => void;
}

interface Command {
  id: string;
  label: string;
  icon: typeof Search;
  href: string;
  section: string;
}

const commands: Command[] = [
  { id: 'dashboard', label: 'Dashboard', icon: LayoutDashboard, href: '/', section: 'Navigation' },
  { id: 'enrich', label: 'Enrich IOC', icon: Search, href: '/enrich', section: 'Navigation' },
  { id: 'iocs', label: 'Browse IOCs', icon: Database, href: '/iocs', section: 'Navigation' },
  { id: 'correlations', label: 'Correlations', icon: GitBranch, href: '/correlations', section: 'Navigation' },
  { id: 'ai', label: 'AI Analysis', icon: Brain, href: '/ai', section: 'Navigation' },
  { id: 'reports', label: 'Reports', icon: FileText, href: '/reports', section: 'Navigation' },
  { id: 'providers', label: 'Providers', icon: Plug, href: '/providers', section: 'System' },
  { id: 'settings', label: 'Settings', icon: Settings, href: '/settings', section: 'System' },
];

export function CommandPalette({ open, onClose, onNavigate }: CommandPaletteProps): JSX.Element | null {
  const [query, setQuery] = useState('');
  const [selectedIndex, setSelectedIndex] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);

  const filtered = commands.filter((c) => c.label.toLowerCase().includes(query.toLowerCase()));

  useEffect(() => {
    if (open) {
      setQuery('');
      setSelectedIndex(0);
      setTimeout(() => inputRef.current?.focus(), 50);
    }
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
      if (e.key === 'ArrowDown') { e.preventDefault(); setSelectedIndex((i) => Math.min(i + 1, filtered.length - 1)); }
      if (e.key === 'ArrowUp') { e.preventDefault(); setSelectedIndex((i) => Math.max(i - 1, 0)); }
      if (e.key === 'Enter' && filtered[selectedIndex]) { onNavigate(filtered[selectedIndex].href); onClose(); }
    };
    document.addEventListener('keydown', handler);
    return () => document.removeEventListener('keydown', handler);
  }, [open, filtered, selectedIndex, onClose, onNavigate]);

  if (!open) return null;

  const grouped = filtered.reduce<Record<string, Command[]>>((acc, cmd) => {
    (acc[cmd.section] ??= []).push(cmd);
    return acc;
  }, {});

  let flatIndex = -1;

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center pt-[15vh] px-4" onClick={onClose}>
      <div className="absolute inset-0 bg-black/20 dark:bg-black/40 animate-fade-in" />
      <div
        className="relative w-full max-w-xl rounded-xl border border-border-default bg-surface-overlay shadow-2xl dark:shadow-dark-2xl animate-scale-in"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Search input */}
        <div className="flex items-center gap-3 border-b border-border-subtle px-4 h-14">
          <Search className="h-5 w-5 text-content-tertiary flex-shrink-0" />
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => { setQuery(e.target.value); setSelectedIndex(0); }}
            placeholder="Search commands, IOCs, providers…"
            className="flex-1 bg-transparent text-base text-content-primary placeholder:text-content-tertiary focus:outline-none"
          />
          <kbd className="text-2xs font-medium text-content-tertiary bg-surface-tertiary px-1.5 py-0.5 rounded border border-border-subtle">ESC</kbd>
        </div>

        {/* Results */}
        <div className="max-h-80 overflow-y-auto p-2">
          {filtered.length === 0 ? (
            <div className="py-8 text-center">
              <p className="text-sm text-content-tertiary">No results for "{query}"</p>
            </div>
          ) : (
            Object.entries(grouped).map(([section, items]) => (
              <div key={section} className="mb-1">
                <p className="px-2.5 py-1.5 text-2xs font-semibold uppercase tracking-wider text-content-tertiary">{section}</p>
                {items.map((cmd) => {
                  flatIndex++;
                  const isSelected = flatIndex === selectedIndex;
                  const Icon = cmd.icon;
                  return (
                    <button
                      key={cmd.id}
                      onClick={() => { onNavigate(cmd.href); onClose(); }}
                      onMouseEnter={() => setSelectedIndex(flatIndex)}
                      className={cn(
                        'flex w-full items-center gap-3 rounded-md px-2.5 py-2 text-sm transition-colors',
                        isSelected ? 'bg-accent-50 text-accent-700 dark:bg-accent-950/50 dark:text-accent-300' : 'text-content-secondary hover:bg-surface-tertiary',
                      )}
                    >
                      <Icon className="h-4 w-4 flex-shrink-0" />
                      <span className="flex-1 text-left">{cmd.label}</span>
                      {isSelected && <ArrowRight className="h-3.5 w-3.5" />}
                    </button>
                  );
                })}
              </div>
            ))
          )}
        </div>

        {/* Footer */}
        <div className="flex items-center justify-between border-t border-border-subtle px-4 h-10 text-2xs text-content-tertiary">
          <div className="flex items-center gap-3">
            <span className="flex items-center gap-1"><kbd className="bg-surface-tertiary px-1 rounded">↑</kbd><kbd className="bg-surface-tertiary px-1 rounded">↓</kbd> navigate</span>
            <span className="flex items-center gap-1"><kbd className="bg-surface-tertiary px-1 rounded">↵</kbd> select</span>
          </div>
          <span>Project-T</span>
        </div>
      </div>
    </div>
  );
}
