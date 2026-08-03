import { useState } from 'react';
import { User, Bell, Shield, Palette, Keyboard, Moon, Sun, Monitor } from 'lucide-react';
import { Card, CardTitle, CardDescription } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Badge } from '@/components/ui/Badge';
import { useTheme, type Theme } from '@/lib/theme';
import { cn } from '@/lib/cn';

type Tab = 'profile' | 'appearance' | 'notifications' | 'security' | 'shortcuts';

const tabs: { id: Tab; label: string; icon: typeof User }[] = [
  { id: 'profile', label: 'Profile', icon: User },
  { id: 'appearance', label: 'Appearance', icon: Palette },
  { id: 'notifications', label: 'Notifications', icon: Bell },
  { id: 'security', label: 'Security', icon: Shield },
  { id: 'shortcuts', label: 'Shortcuts', icon: Keyboard },
];

export function SettingsPage(): JSX.Element {
  const [tab, setTab] = useState<Tab>('profile');
  const { theme, setTheme } = useTheme();

  return (
    <div className="max-w-4xl mx-auto px-6 py-6 space-y-6">
      <div>
        <h1 className="text-xl font-bold text-content-primary">Settings</h1>
        <p className="text-sm text-content-tertiary mt-0.5">Manage your account and platform preferences</p>
      </div>

      <div className="flex gap-6">
        {/* Tab sidebar */}
        <nav className="w-48 flex-shrink-0">
          <ul className="space-y-0.5">
            {tabs.map((t) => (
              <li key={t.id}>
                <button
                  onClick={() => setTab(t.id)}
                  className={cn(
                    'flex w-full items-center gap-2.5 rounded-md px-3 py-2 text-sm font-medium transition-colors',
                    tab === t.id
                      ? 'bg-accent-50 text-accent-700 dark:bg-accent-950/50 dark:text-accent-300'
                      : 'text-content-secondary hover:bg-surface-tertiary hover:text-content-primary',
                  )}
                >
                  <t.icon className="h-4 w-4" />
                  {t.label}
                </button>
              </li>
            ))}
          </ul>
        </nav>

        {/* Tab content */}
        <div className="flex-1 min-w-0">
          {tab === 'profile' && (
            <Card className="space-y-5">
              <div>
                <CardTitle>Profile</CardTitle>
                <CardDescription>Your analyst profile information</CardDescription>
              </div>
              <div className="flex items-center gap-4">
                <div className="flex h-16 w-16 items-center justify-center rounded-full bg-gradient-to-br from-accent-500 to-accent-700 text-white text-xl font-bold">SA</div>
                <Button variant="outline" size="sm">Change Avatar</Button>
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-xs font-medium text-content-secondary mb-1.5">Full Name</label>
                  <Input defaultValue="SOC Analyst" />
                </div>
                <div>
                  <label className="block text-xs font-medium text-content-secondary mb-1.5">Email</label>
                  <Input defaultValue="analyst@projectt.io" />
                </div>
                <div>
                  <label className="block text-xs font-medium text-content-secondary mb-1.5">Role</label>
                  <Input defaultValue="Senior Threat Analyst" disabled />
                </div>
                <div>
                  <label className="block text-xs font-medium text-content-secondary mb-1.5">Tenant</label>
                  <Input defaultValue="acme-corp" disabled />
                </div>
              </div>
              <div className="flex justify-end gap-2 border-t border-border-subtle pt-4">
                <Button variant="ghost" size="sm">Cancel</Button>
                <Button variant="primary" size="sm">Save Changes</Button>
              </div>
            </Card>
          )}

          {tab === 'appearance' && (
            <Card className="space-y-5">
              <div>
                <CardTitle>Appearance</CardTitle>
                <CardDescription>Customize how Project-T looks</CardDescription>
              </div>
              <div>
                <label className="block text-sm font-medium text-content-primary mb-2">Theme</label>
                <div className="grid grid-cols-3 gap-3">
                  {([
                    { value: 'light' as Theme, label: 'Light', icon: Sun },
                    { value: 'dark' as Theme, label: 'Dark', icon: Moon },
                    { value: 'system' as Theme, label: 'System', icon: Monitor },
                  ]).map((opt) => (
                    <button
                      key={opt.value}
                      onClick={() => setTheme(opt.value)}
                      className={cn(
                        'flex flex-col items-center gap-2 rounded-lg border p-4 transition-all',
                        theme === opt.value
                          ? 'border-accent-500 bg-accent-50 dark:bg-accent-950/30 ring-2 ring-accent-500/20'
                          : 'border-border-default hover:border-border-strong hover:bg-surface-secondary',
                      )}
                    >
                      <opt.icon className="h-5 w-5 text-content-secondary" />
                      <span className="text-sm font-medium">{opt.label}</span>
                    </button>
                  ))}
                </div>
              </div>
              <div className="border-t border-border-subtle pt-4">
                <label className="block text-sm font-medium text-content-primary mb-2">Density</label>
                <div className="flex gap-2">
                  <Button variant="outline" size="sm">Comfortable</Button>
                  <Button variant="ghost" size="sm">Compact</Button>
                </div>
              </div>
            </Card>
          )}

          {tab === 'notifications' && (
            <Card className="space-y-4">
              <div>
                <CardTitle>Notifications</CardTitle>
                <CardDescription>Configure alert preferences</CardDescription>
              </div>
              {[
                { label: 'High-threat IOCs', desc: 'When an IOC is flagged malicious by 3+ providers', enabled: true },
                { label: 'Provider health', desc: 'When a provider goes degraded or offline', enabled: true },
                { label: 'New correlations', desc: 'When a new correlation cluster is discovered', enabled: false },
                { label: 'AI analysis complete', desc: 'When AI agents finish analyzing an IOC', enabled: true },
                { label: 'Weekly digest', desc: 'Summary of platform activity every Monday', enabled: false },
              ].map((n) => (
                <div key={n.label} className="flex items-center justify-between border-b border-border-subtle last:border-0 pb-3 last:pb-0">
                  <div>
                    <p className="text-sm font-medium text-content-primary">{n.label}</p>
                    <p className="text-xs text-content-tertiary">{n.desc}</p>
                  </div>
                  <button
                    className={cn(
                      'relative h-6 w-11 rounded-full transition-colors',
                      n.enabled ? 'bg-accent-600' : 'bg-surface-tertiary',
                    )}
                  >
                    <span className={cn('absolute top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-transform', n.enabled ? 'translate-x-5' : 'translate-x-0.5')} />
                  </button>
                </div>
              ))}
            </Card>
          )}

          {tab === 'security' && (
            <Card className="space-y-4">
              <div>
                <CardTitle>Security</CardTitle>
                <CardDescription>Authentication and access control</CardDescription>
              </div>
              <div className="flex items-center justify-between border-b border-border-subtle pb-3">
                <div>
                  <p className="text-sm font-medium text-content-primary">API Key</p>
                  <p className="text-xs text-content-tertiary font-mono">ptk_••••••••••••3a7f</p>
                </div>
                <Button variant="outline" size="sm">Rotate</Button>
              </div>
              <div className="flex items-center justify-between border-b border-border-subtle pb-3">
                <div>
                  <p className="text-sm font-medium text-content-primary">Two-Factor Authentication</p>
                  <p className="text-xs text-content-tertiary">TOTP via authenticator app</p>
                </div>
                <Badge variant="success" size="sm" dot>Enabled</Badge>
              </div>
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm font-medium text-content-primary">Session Timeout</p>
                  <p className="text-xs text-content-tertiary">Automatic logout after inactivity</p>
                </div>
                <Badge variant="info" size="sm">30 minutes</Badge>
              </div>
            </Card>
          )}

          {tab === 'shortcuts' && (
            <Card className="space-y-3">
              <div>
                <CardTitle>Keyboard Shortcuts</CardTitle>
                <CardDescription>Speed up your workflow</CardDescription>
              </div>
              {[
                { keys: ['⌘', 'K'], action: 'Open command palette' },
                { keys: ['⌘', '/'], action: 'Search IOCs' },
                { keys: ['G', 'D'], action: 'Go to Dashboard' },
                { keys: ['G', 'E'], action: 'Go to Enrich' },
                { keys: ['G', 'I'], action: 'Go to IOCs' },
                { keys: ['G', 'P'], action: 'Go to Providers' },
                { keys: ['?'], action: 'Show shortcuts' },
                { keys: ['ESC'], action: 'Close dialog' },
              ].map((s) => (
                <div key={s.action} className="flex items-center justify-between border-b border-border-subtle last:border-0 pb-2 last:pb-0">
                  <span className="text-sm text-content-secondary">{s.action}</span>
                  <div className="flex items-center gap-1">
                    {s.keys.map((k) => <kbd key={k} className="text-xs font-medium text-content-secondary bg-surface-tertiary px-1.5 py-0.5 rounded border border-border-subtle">{k}</kbd>)}
                  </div>
                </div>
              ))}
            </Card>
          )}
        </div>
      </div>
    </div>
  );
}
