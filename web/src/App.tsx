import { useState, useCallback, useEffect } from 'react';
import { Sidebar } from '@/components/layout/Sidebar';
import { TopBar } from '@/components/layout/TopBar';
import { CommandPalette } from '@/components/layout/CommandPalette';
import { DashboardPage } from '@/pages/Dashboard';
import { EnrichPage } from '@/pages/Enrich';
import { IOCsPage } from '@/pages/IOCs';
import { ProvidersPage } from '@/pages/Providers';
import { SettingsPage } from '@/pages/Settings';
import { CorrelationsPage } from '@/pages/Correlations';
import { AIPage } from '@/pages/AI';
import { ReportsPage } from '@/pages/Reports';

type Route = '/' | '/enrich' | '/iocs' | '/correlations' | '/ai' | '/reports' | '/providers' | '/settings';

const breadcrumbMap: Record<string, string[]> = {
  '/': ['Project-T', 'Dashboard'],
  '/enrich': ['Project-T', 'Enrich IOC'],
  '/iocs': ['Project-T', 'Intelligence', 'IOCs'],
  '/correlations': ['Project-T', 'Intelligence', 'Correlations'],
  '/ai': ['Project-T', 'Intelligence', 'AI Analysis'],
  '/reports': ['Project-T', 'Intelligence', 'Reports'],
  '/providers': ['Project-T', 'System', 'Providers'],
  '/settings': ['Project-T', 'System', 'Settings'],
};

export function App(): JSX.Element {
  const [route, setRoute] = useState<Route>('/');
  const [collapsed, setCollapsed] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);

  const navigate = useCallback((path: string) => {
    setRoute(path as Route);
  }, []);

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
        e.preventDefault();
        setPaletteOpen((o) => !o);
      }
    };
    document.addEventListener('keydown', handler);
    return () => document.removeEventListener('keydown', handler);
  }, []);

  const renderPage = () => {
    switch (route) {
      case '/': return <DashboardPage />;
      case '/enrich': return <EnrichPage />;
      case '/iocs': return <IOCsPage />;
      case '/correlations': return <CorrelationsPage />;
      case '/ai': return <AIPage />;
      case '/reports': return <ReportsPage />;
      case '/providers': return <ProvidersPage />;
      case '/settings': return <SettingsPage />;
      default: return <DashboardPage />;
    }
  };

  return (
    <div className="flex h-screen overflow-hidden bg-surface-primary">
      <Sidebar collapsed={collapsed} onToggle={() => setCollapsed(!collapsed)} activePath={route} onNavigate={navigate} />
      <div className="flex flex-1 flex-col overflow-hidden">
        <TopBar breadcrumb={breadcrumbMap[route] ?? ['Project-T']} onCommandPalette={() => setPaletteOpen(true)} />
        <main className="flex-1 overflow-y-auto">
          <div key={route} className="animate-fade-in-up">
            {renderPage()}
          </div>
        </main>
      </div>
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} onNavigate={navigate} />
    </div>
  );
}
