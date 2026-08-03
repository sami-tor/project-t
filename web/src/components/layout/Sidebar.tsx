import {

  LayoutDashboard,
  Search,
  Database,
  Plug,
  GitBranch,
  Brain,
  FileText,
  Settings,
  ChevronLeft,
  ChevronRight,
  Shield,
} from 'lucide-react';
import { cn } from '@/lib/cn';

interface NavItem {
  label: string;
  icon: typeof LayoutDashboard;
  href: string;
  badge?: string;
}

interface NavSection {
  title: string;
  items: NavItem[];
}

const navSections: NavSection[] = [
  {
    title: 'Overview',
    items: [
      { label: 'Dashboard', icon: LayoutDashboard, href: '/' },
      { label: 'Enrich IOC', icon: Search, href: '/enrich' },
    ],
  },
  {
    title: 'Intelligence',
    items: [
      { label: 'IOCs', icon: Database, href: '/iocs', badge: '12.4K' },
      { label: 'Correlations', icon: GitBranch, href: '/correlations' },
      { label: 'AI Analysis', icon: Brain, href: '/ai' },
      { label: 'Reports', icon: FileText, href: '/reports' },
    ],
  },
  {
    title: 'System',
    items: [
      { label: 'Providers', icon: Plug, href: '/providers' },
      { label: 'Settings', icon: Settings, href: '/settings' },
    ],
  },
];

interface SidebarProps {
  collapsed: boolean;
  onToggle: () => void;
  activePath: string;
  onNavigate: (path: string) => void;
}

export function Sidebar({ collapsed, onToggle, activePath, onNavigate }: SidebarProps): JSX.Element {
  return (
    <aside
      className={cn(
        'flex flex-col border-r border-border-subtle bg-surface-secondary',
        'transition-all duration-300 ease-out-expo',
        collapsed ? 'w-16' : 'w-60',
      )}
    >
      {/* Logo */}
      <div className={cn('flex h-14 items-center border-b border-border-subtle', collapsed ? 'justify-center px-2' : 'px-4')}>
        <div className="flex items-center gap-2.5 overflow-hidden">
          <div className="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-lg bg-accent-600 shadow-sm">
            <Shield className="h-4.5 w-4.5 text-white" strokeWidth={2.5} />
          </div>
          {!collapsed && (
            <div className="flex flex-col min-w-0 animate-fade-in">
              <span className="text-sm font-bold text-content-primary tracking-tight">Project-T</span>
              <span className="text-2xs text-content-tertiary">Threat Intelligence</span>
            </div>
          )}
        </div>
      </div>

      {/* Navigation */}
      <nav className="flex-1 overflow-y-auto py-3">
        {navSections.map((section) => (
          <div key={section.title} className="mb-4">
            {!collapsed && (
              <h2 className="px-4 mb-1.5 text-2xs font-semibold uppercase tracking-wider text-content-tertiary">
                {section.title}
              </h2>
            )}
            <ul className="space-y-0.5 px-2">
              {section.items.map((item) => {
                const isActive = activePath === item.href || (item.href !== '/' && activePath.startsWith(item.href));
                const Icon = item.icon;
                return (
                  <li key={item.href}>
                    <button
                      onClick={() => onNavigate(item.href)}
                      title={collapsed ? item.label : undefined}
                      className={cn(
                        'group relative flex w-full items-center rounded-md text-sm font-medium',
                        'transition-all duration-175 ease-out-expo',
                        collapsed ? 'h-9 justify-center' : 'h-9 px-3 gap-3',
                        isActive
                          ? 'bg-accent-50 text-accent-700 dark:bg-accent-950/50 dark:text-accent-300'
                          : 'text-content-secondary hover:bg-surface-tertiary hover:text-content-primary',
                      )}
                    >
                      {isActive && (
                        <span className="absolute left-0 top-1/2 h-5 w-0.5 -translate-y-1/2 rounded-full bg-accent-600" />
                      )}
                      <Icon className={cn('flex-shrink-0', collapsed ? 'h-5 w-5' : 'h-4.5 w-4.5')} strokeWidth={2} />
                      {!collapsed && <span className="flex-1 text-left truncate">{item.label}</span>}
                      {!collapsed && item.badge && (
                        <span className="text-2xs font-semibold text-content-tertiary bg-surface-tertiary px-1.5 py-0.5 rounded">
                          {item.badge}
                        </span>
                      )}
                    </button>
                  </li>
                );
              })}
            </ul>
          </div>
        ))}
      </nav>

      {/* Collapse toggle */}
      <div className="border-t border-border-subtle p-2">
        <button
          onClick={onToggle}
          className={cn(
            'flex w-full items-center rounded-md text-content-tertiary hover:text-content-primary hover:bg-surface-tertiary',
            'transition-all duration-175 ease-out-expo h-8',
            collapsed ? 'justify-center' : 'px-3 gap-2 text-xs',
          )}
        >
          {collapsed ? <ChevronRight className="h-4 w-4" /> : <ChevronLeft className="h-4 w-4" />}
          {!collapsed && <span>Collapse</span>}
        </button>
      </div>
    </aside>
  );
}
