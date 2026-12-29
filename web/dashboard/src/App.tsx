import { FormEvent, useCallback, useEffect, useMemo, useState } from 'react';
import {
  api,
  ApiError,
  type App,
  type AuditEvent,
  type CreateAppInput,
  type Role,
  type User,
  setCsrfToken,
} from './lib/api';

type Page = 'apps' | 'audit' | 'users';

type Notice = { kind: 'error' | 'success' | 'info'; message: string };

function formatDate(value?: string) {
  if (!value) return '-';
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return value;
  return d.toLocaleString();
}

function statusTone(state: string) {
  const s = state.toLowerCase();
  if (s.includes('run') || s === 'healthy' || s === 'active') {
    return 'bg-emerald-900/60 text-emerald-300 border-emerald-700';
  }
  if (s.includes('stop') || s.includes('exit') || s === 'inactive') {
    return 'bg-slate-800 text-slate-300 border-slate-600';
  }
  if (s.includes('fail') || s.includes('error') || s.includes('dead')) {
    return 'bg-rose-900/60 text-rose-300 border-rose-700';
  }
  if (s.includes('start') || s.includes('restart') || s.includes('pending')) {
    return 'bg-amber-900/60 text-amber-300 border-amber-700';
  }
  return 'bg-slate-800 text-slate-300 border-slate-600';
}

function StatusPill({ label }: { label: string }) {
  return (
    <span
      className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium ${statusTone(label)}`}
    >
      {label || 'unknown'}
    </span>
  );
}

function Banner({ notice, onDismiss }: { notice: Notice | null; onDismiss?: () => void }) {
  if (!notice) return null;
  const styles =
    notice.kind === 'error'
      ? 'border-rose-800 bg-rose-950/70 text-rose-200'
      : notice.kind === 'success'
        ? 'border-emerald-800 bg-emerald-950/70 text-emerald-200'
        : 'border-sky-800 bg-sky-950/70 text-sky-200';
  return (
    <div
      className={`flex items-start justify-between gap-3 rounded-md border px-4 py-3 text-sm ${styles}`}
      role={notice.kind === 'error' ? 'alert' : 'status'}
      aria-live="polite"
    >
      <p>{notice.message}</p>
      {onDismiss && (
        <button
          type="button"
          className="text-current/80 hover:text-current"
          onClick={onDismiss}
          aria-label="Dismiss message"
        >
          ×
        </button>
      )}
    </div>
  );
}

function Field({
  label,
  htmlFor,
  children,
  hint,
}: {
  label: string;
  htmlFor: string;
  children: React.ReactNode;
  hint?: string;
}) {
  return (
    <div>
      <label className="label" htmlFor={htmlFor}>
        {label}
      </label>
      {children}
      {hint && <p className="mt-1 text-xs text-slate-400">{hint}</p>}
    </div>
  );
}

function parseEnvLines(rows: Array<{ key: string; value: string }>): {
  env: Record<string, string>;
  error?: string;
} {
  const env: Record<string, string> = {};
  for (const row of rows) {
    const key = row.key.trim();
    const value = row.value;
    if (!key && !value) continue;
    if (!key) return { env: {}, error: 'Environment variable key cannot be empty.' };
    if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(key)) {
      return { env: {}, error: `Invalid env key "${key}". Use letters, numbers, and underscores.` };
    }
    if (Object.prototype.hasOwnProperty.call(env, key)) {
      return { env: {}, error: `Duplicate env key "${key}".` };
    }
    env[key] = value;
  }
  return { env };
}

function LoginScreen({ onAuthenticated }: { onAuthenticated: (user: User) => void }) {
  const [mode, setMode] = useState<'login' | 'setup'>('login');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState<Notice | null>(null);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setNotice(null);
    const trimmedEmail = email.trim();
    if (!trimmedEmail || !password) {
      setNotice({ kind: 'error', message: 'Email and password are required.' });
      return;
    }
    if (mode === 'setup' && password.length < 8) {
      setNotice({ kind: 'error', message: 'Password must be at least 8 characters for setup.' });
      return;
    }
    setBusy(true);
    try {
      const res =
        mode === 'setup'
          ? await api.setup(trimmedEmail, password)
          : await api.login(trimmedEmail, password);
      setCsrfToken(res.csrf_token);
      onAuthenticated(res.user);
    } catch (err) {
      if (err instanceof ApiError) {
        const msg = err.message.toLowerCase();
        const noUsers =
          err.status === 409 ||
          msg.includes('no users') ||
          msg.includes('setup') ||
          err.code === 'setup_required' ||
          err.code === 'no_users';
        if (mode === 'login' && noUsers) {
          setMode('setup');
          setNotice({
            kind: 'info',
            message: 'No users exist yet. Create the initial administrator account.',
          });
        } else {
          setNotice({ kind: 'error', message: err.message });
        }
      } else {
        setNotice({ kind: 'error', message: 'Unable to reach the TigerOS API.' });
      }
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="min-h-screen bg-slate-950 px-4 py-10 flex items-center justify-center">
      <div className="w-full max-w-md">
        <div className="mb-8 text-center">
          <div className="inline-flex items-center gap-2 rounded-full border border-brand-700/50 bg-brand-950/30 px-3 py-1 text-xs font-semibold uppercase tracking-wider text-brand-100 mb-4">
            <span className="h-2 w-2 rounded-full bg-brand-500" aria-hidden="true" />
            Self-hosted platform
          </div>
          <h1 className="text-3xl font-bold text-white">TigerOS</h1>
          <p className="mt-2 text-sm text-slate-400">
            {mode === 'setup'
              ? 'Create the initial administrator account.'
              : 'Sign in to manage your applications.'}
          </p>
        </div>

        <div className="card p-6">
          <div className="mb-5 flex rounded-md border border-slate-800 bg-slate-950 p-1 text-sm">
            <button
              type="button"
              className={`flex-1 rounded px-3 py-2 font-medium ${mode === 'login' ? 'bg-slate-800 text-white' : 'text-slate-400 hover:text-slate-200'}`}
              onClick={() => {
                setMode('login');
                setNotice(null);
              }}
            >
              Sign in
            </button>
            <button
              type="button"
              className={`flex-1 rounded px-3 py-2 font-medium ${mode === 'setup' ? 'bg-slate-800 text-white' : 'text-slate-400 hover:text-slate-200'}`}
              onClick={() => {
                setMode('setup');
                setNotice(null);
              }}
            >
              Initial setup
            </button>
          </div>

          <div className="space-y-4">
            <Banner notice={notice} onDismiss={() => setNotice(null)} />
            <form className="space-y-4" onSubmit={handleSubmit}>
              <Field label="Email" htmlFor="email">
                <input
                  id="email"
                  name="email"
                  type="email"
                  autoComplete="email"
                  className="input"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  required
                  placeholder="admin@example.com"
                />
              </Field>
              <Field
                label="Password"
                htmlFor="password"
                hint={mode === 'setup' ? 'Use at least 8 characters.' : undefined}
              >
                <input
                  id="password"
                  name="password"
                  type="password"
                  autoComplete={mode === 'setup' ? 'new-password' : 'current-password'}
                  className="input"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  required
                  minLength={mode === 'setup' ? 8 : undefined}
                />
              </Field>
              <button type="submit" className="btn-primary w-full" disabled={busy}>
                {busy ? 'Working...' : mode === 'setup' ? 'Create admin account' : 'Sign in'}
              </button>
            </form>
          </div>
        </div>
        <p className="mt-4 text-center text-xs text-slate-500">
          API: {import.meta.env.VITE_API_BASE_URL || 'same origin'}
        </p>
      </div>
    </div>
  );
}

type EnvRow = { key: string; value: string };

const defaultCreateForm = {
  name: '',
  image: '',
  cpu_millis: 500,
  memory_mb: 256,
  restart_policy: 'unless-stopped',
  env: [{ key: '', value: '' }] as EnvRow[],
};

function CreateAppDialog({
  open,
  onClose,
  onCreated,
}: {
  open: boolean;
  onClose: () => void;
  onCreated: (app: App) => void;
}) {
  const [form, setForm] = useState(defaultCreateForm);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (open) {
      setForm(defaultCreateForm);
      setError(null);
      setBusy(false);
    }
  }, [open]);

  if (!open) return null;

  function updateEnv(index: number, field: keyof EnvRow, value: string) {
    setForm((f) => {
      const env = [...f.env];
      env[index] = { ...env[index], [field]: value };
      return { ...f, env };
    });
  }

  function addEnvRow() {
    setForm((f) => ({ ...f, env: [...f.env, { key: '', value: '' }] }));
  }

  function removeEnvRow(index: number) {
    setForm((f) => {
      const env = f.env.filter((_, i) => i !== index);
      return { ...f, env: env.length ? env : [{ key: '', value: '' }] };
    });
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    const name = form.name.trim();
    const image = form.image.trim();
    if (!name) return setError('Name is required.');
    if (!/^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$/.test(name)) {
      return setError(
        'Name must be 3-63 chars: lowercase letters, numbers, hyphens; start/end with alphanumeric.',
      );
    }
    if (!image) return setError('Image is required.');
    if (!Number.isFinite(form.cpu_millis) || form.cpu_millis < 100 || form.cpu_millis > 4000) {
      return setError('CPU must be between 100 and 4000 millicores.');
    }
    if (!Number.isFinite(form.memory_mb) || form.memory_mb < 64 || form.memory_mb > 8192) {
      return setError('Memory must be between 64 and 8192 MB.');
    }
    if (!form.restart_policy) return setError('Restart policy is required.');
    const parsed = parseEnvLines(form.env);
    if (parsed.error) return setError(parsed.error);

    const payload: CreateAppInput = {
      name,
      image,
      env: parsed.env,
      cpu_millis: Math.round(form.cpu_millis),
      memory_mb: Math.round(form.memory_mb),
      restart_policy: form.restart_policy,
    };

    setBusy(true);
    try {
      const app = await api.createApp(payload);
      onCreated(app);
      onClose();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to create app.');
    } finally {
      setBusy(false);
    }
  }

  return (
    <div
      className="fixed inset-0 z-40 flex items-center justify-center bg-black/60 px-4 py-6"
      role="dialog"
      aria-modal="true"
      aria-labelledby="create-app-title"
    >
      <div className="card w-full max-w-2xl max-h-full overflow-auto p-6">
        <div className="flex items-start justify-between gap-4 mb-5">
          <div>
            <h2 id="create-app-title" className="text-lg font-semibold text-white">
              Create application
            </h2>
            <p className="text-sm text-slate-400 mt-1">
              Deploy a container image as a managed TigerOS app.
            </p>
          </div>
          <button type="button" className="btn-ghost" onClick={onClose} aria-label="Close dialog">
            Close
          </button>
        </div>

        {error && (
          <div className="mb-4">
            <Banner notice={{ kind: 'error', message: error }} />
          </div>
        )}

        <form className="space-y-4" onSubmit={handleSubmit}>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Name" htmlFor="app-name" hint="Lowercase letters, numbers, hyphens.">
              <input
                id="app-name"
                className="input"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                placeholder="my-bot"
                required
                maxLength={63}
              />
            </Field>
            <Field label="Image" htmlFor="app-image" hint="OCI image reference.">
              <input
                id="app-image"
                className="input"
                value={form.image}
                onChange={(e) => setForm({ ...form, image: e.target.value })}
                placeholder="ghcr.io/example/app:1.0"
                required
              />
            </Field>
          </div>

          <div className="grid gap-4 sm:grid-cols-3">
            <Field label="CPU (millicores)" htmlFor="app-cpu">
              <input
                id="app-cpu"
                type="number"
                min={100}
                max={4000}
                step={50}
                className="input"
                value={form.cpu_millis}
                onChange={(e) => setForm({ ...form, cpu_millis: Number(e.target.value) })}
                required
              />
            </Field>
            <Field label="Memory (MB)" htmlFor="app-memory">
              <input
                id="app-memory"
                type="number"
                min={64}
                max={8192}
                step={64}
                className="input"
                value={form.memory_mb}
                onChange={(e) => setForm({ ...form, memory_mb: Number(e.target.value) })}
                required
              />
            </Field>
            <Field label="Restart policy" htmlFor="app-restart">
              <select
                id="app-restart"
                className="input"
                value={form.restart_policy}
                onChange={(e) => setForm({ ...form, restart_policy: e.target.value })}
              >
                <option value="unless-stopped">unless-stopped</option>
                <option value="always">always</option>
                <option value="on-failure">on-failure</option>
                <option value="no">no</option>
              </select>
            </Field>
          </div>

          <div>
            <div className="flex items-center justify-between mb-2">
              <span className="label mb-0">Environment variables</span>
              <button type="button" className="btn-ghost text-xs" onClick={addEnvRow}>
                + Add variable
              </button>
            </div>
            <div className="space-y-2">
              {form.env.map((row, i) => (
                <div key={i} className="grid gap-2 sm:grid-cols-[1fr_1fr_auto]">
                  <input
                    aria-label={`Environment key ${i + 1}`}
                    className="input"
                    placeholder="KEY"
                    value={row.key}
                    onChange={(e) => updateEnv(i, 'key', e.target.value)}
                  />
                  <input
                    aria-label={`Environment value ${i + 1}`}
                    className="input"
                    placeholder="value"
                    value={row.value}
                    onChange={(e) => updateEnv(i, 'value', e.target.value)}
                  />
                  <button
                    type="button"
                    className="btn-secondary"
                    onClick={() => removeEnvRow(i)}
                    aria-label={`Remove environment variable ${i + 1}`}
                  >
                    Remove
                  </button>
                </div>
              ))}
            </div>
          </div>

          <div className="flex items-center justify-end gap-3 pt-2 border-t border-slate-800">
            <button type="button" className="btn-secondary" onClick={onClose} disabled={busy}>
              Cancel
            </button>
            <button type="submit" className="btn-primary" disabled={busy}>
              {busy ? 'Creating...' : 'Create app'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

function LogsPanel({ app, onClose }: { app: App; onClose: () => void }) {
  const [lines, setLines] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.getLogs(app.id, 100);
      setLines(res.lines || []);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to load logs.');
    } finally {
      setLoading(false);
    }
  }, [app.id]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <div
      className="fixed inset-0 z-40 flex justify-end bg-black/40"
      role="dialog"
      aria-modal="true"
      aria-label={`Logs for ${app.name}`}
    >
      <div className="h-full w-full max-w-3xl border-l border-slate-800 bg-slate-950 shadow-2xl flex flex-col">
        <div className="flex items-start justify-between gap-4 border-b border-slate-800 px-5 py-4">
          <div>
            <h2 className="text-lg font-semibold text-white">Logs: {app.name}</h2>
            <p className="text-xs text-slate-400 mt-1">Last 100 lines. Manual refresh only.</p>
          </div>
          <div className="flex items-center gap-2">
            <button
              type="button"
              className="btn-secondary"
              onClick={() => void load()}
              disabled={loading}
            >
              {loading ? 'Loading...' : 'Refresh'}
            </button>
            <button type="button" className="btn-ghost" onClick={onClose}>
              Close
            </button>
          </div>
        </div>
        <div className="flex-1 overflow-auto p-5">
          {error && <Banner notice={{ kind: 'error', message: error }} />}
          {!error && loading && <p className="text-sm text-slate-400">Loading logs...</p>}
          {!error && !loading && lines.length === 0 && (
            <p className="text-sm text-slate-400">No logs available.</p>
          )}
          {!error && !loading && lines.length > 0 && (
            <pre className="whitespace-pre-wrap break-words rounded-md border border-slate-800 bg-slate-900 p-4 text-xs leading-5 text-slate-200 font-mono">
              {lines.join('\n')}
            </pre>
          )}
        </div>
      </div>
    </div>
  );
}

function AppsPage({ isAdmin }: { isAdmin: boolean }) {
  const [apps, setApps] = useState<App[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<Notice | null>(null);
  const [showCreate, setShowCreate] = useState(false);
  const [logsApp, setLogsApp] = useState<App | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.listApps();
      setApps(res.items || []);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to load apps.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function runAction(app: App, action: 'start' | 'stop' | 'restart' | 'delete') {
    const label = action === 'delete' ? `Delete ${app.name}? This cannot be undone.` : null;
    if (label && !window.confirm(label)) return;
    setBusyId(app.id);
    setNotice(null);
    try {
      if (action === 'delete') {
        await api.deleteApp(app.id);
        setApps((prev) => prev.filter((a) => a.id !== app.id));
        setNotice({ kind: 'success', message: `Deleted ${app.name}.` });
      } else {
        const updated =
          action === 'start'
            ? await api.startApp(app.id)
            : action === 'stop'
              ? await api.stopApp(app.id)
              : await api.restartApp(app.id);
        setApps((prev) => prev.map((a) => (a.id === app.id ? updated : a)));
        setNotice({ kind: 'success', message: `${action} requested for ${app.name}.` });
      }
    } catch (err) {
      setNotice({
        kind: 'error',
        message: err instanceof ApiError ? err.message : `Failed to ${action} app.`,
      });
    } finally {
      setBusyId(null);
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h2 className="text-2xl font-semibold text-white">Applications</h2>
          <p className="text-sm text-slate-400 mt-1">
            Manage containerized workloads on this TigerOS node.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button
            type="button"
            className="btn-secondary"
            onClick={() => void load()}
            disabled={loading}
          >
            {loading ? 'Refreshing...' : 'Refresh'}
          </button>
          <button type="button" className="btn-primary" onClick={() => setShowCreate(true)}>
            Create app
          </button>
        </div>
      </div>

      <Banner notice={notice} onDismiss={() => setNotice(null)} />
      {error && <Banner notice={{ kind: 'error', message: error }} />}

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="min-w-full divide-y divide-slate-800 text-sm">
            <thead className="bg-slate-950/60 text-left text-slate-400">
              <tr>
                <th className="px-4 py-3 font-medium">Name</th>
                <th className="px-4 py-3 font-medium">Image</th>
                <th className="px-4 py-3 font-medium">Status</th>
                <th className="px-4 py-3 font-medium">Resources</th>
                <th className="px-4 py-3 font-medium">Created</th>
                <th className="px-4 py-3 font-medium text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800">
              {loading && (
                <tr>
                  <td className="px-4 py-10 text-center text-slate-400" colSpan={6}>
                    Loading applications...
                  </td>
                </tr>
              )}
              {!loading && apps.length === 0 && !error && (
                <tr>
                  <td className="px-4 py-10 text-center text-slate-400" colSpan={6}>
                    <div className="space-y-2">
                      <p className="font-medium text-slate-300">No applications yet</p>
                      <p className="text-sm">Create your first app to get started.</p>
                    </div>
                  </td>
                </tr>
              )}
              {!loading &&
                apps.map((app) => {
                  const busy = busyId === app.id;
                  return (
                    <tr key={app.id} className="align-top">
                      <td className="px-4 py-3">
                        <div className="font-medium text-white">{app.name}</div>
                        <div className="text-xs text-slate-500 font-mono mt-0.5">{app.id}</div>
                      </td>
                      <td className="px-4 py-3 text-slate-300">
                        <span className="font-mono text-xs break-all">{app.image}</span>
                      </td>
                      <td className="px-4 py-3">
                        <div className="flex flex-col gap-1">
                          <StatusPill label={app.status?.state || 'unknown'} />
                          {app.status?.health && (
                            <span className="text-xs text-slate-400">
                              health: {app.status.health}
                            </span>
                          )}
                          <span className="text-xs text-slate-500">
                            desired: {app.desired_state}
                          </span>
                        </div>
                      </td>
                      <td className="px-4 py-3 text-slate-300 whitespace-nowrap">
                        <div>{app.cpu_millis} mCPU</div>
                        <div className="text-slate-400">{app.memory_mb} MB</div>
                      </td>
                      <td className="px-4 py-3 text-slate-400 whitespace-nowrap">
                        {formatDate(app.created_at)}
                      </td>
                      <td className="px-4 py-3">
                        <div className="flex flex-wrap justify-end gap-2">
                          <button
                            type="button"
                            className="btn-secondary"
                            onClick={() => setLogsApp(app)}
                            disabled={busy}
                          >
                            Logs
                          </button>
                          <button
                            type="button"
                            className="btn-secondary"
                            onClick={() => void runAction(app, 'start')}
                            disabled={busy}
                          >
                            Start
                          </button>
                          <button
                            type="button"
                            className="btn-secondary"
                            onClick={() => void runAction(app, 'stop')}
                            disabled={busy}
                          >
                            Stop
                          </button>
                          <button
                            type="button"
                            className="btn-secondary"
                            onClick={() => void runAction(app, 'restart')}
                            disabled={busy}
                          >
                            Restart
                          </button>
                          <button
                            type="button"
                            className="btn-danger"
                            onClick={() => void runAction(app, 'delete')}
                            disabled={busy}
                          >
                            Delete
                          </button>
                        </div>
                      </td>
                    </tr>
                  );
                })}
            </tbody>
          </table>
        </div>
      </div>
      {!isAdmin && (
        <p className="text-xs text-slate-500">Some actions may be restricted by your role.</p>
      )}

      <CreateAppDialog
        open={showCreate}
        onClose={() => setShowCreate(false)}
        onCreated={(app) => {
          setApps((prev) => [app, ...prev]);
          setNotice({ kind: 'success', message: `Created ${app.name}.` });
        }}
      />
      {logsApp && <LogsPanel app={logsApp} onClose={() => setLogsApp(null)} />}
    </div>
  );
}

function AuditPage() {
  const [items, setItems] = useState<AuditEvent[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.listAudit();
      setItems(res.items || []);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to load audit events.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h2 className="text-2xl font-semibold text-white">Audit log</h2>
          <p className="text-sm text-slate-400 mt-1">
            Security-relevant actions recorded by the TigerOS API.
          </p>
        </div>
        <button
          type="button"
          className="btn-secondary"
          onClick={() => void load()}
          disabled={loading}
        >
          {loading ? 'Refreshing...' : 'Refresh'}
        </button>
      </div>
      {error && <Banner notice={{ kind: 'error', message: error }} />}
      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="min-w-full divide-y divide-slate-800 text-sm">
            <thead className="bg-slate-950/60 text-left text-slate-400">
              <tr>
                <th className="px-4 py-3 font-medium">Time</th>
                <th className="px-4 py-3 font-medium">Actor</th>
                <th className="px-4 py-3 font-medium">Action</th>
                <th className="px-4 py-3 font-medium">Target</th>
                <th className="px-4 py-3 font-medium">Result</th>
                <th className="px-4 py-3 font-medium">IP</th>
                <th className="px-4 py-3 font-medium">Request ID</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800">
              {loading && (
                <tr>
                  <td className="px-4 py-10 text-center text-slate-400" colSpan={7}>
                    Loading audit events...
                  </td>
                </tr>
              )}
              {!loading && items.length === 0 && !error && (
                <tr>
                  <td className="px-4 py-10 text-center text-slate-400" colSpan={7}>
                    No audit events found.
                  </td>
                </tr>
              )}
              {!loading &&
                items.map((ev, idx) => {
                  const target =
                    ev.target || [ev.target_type, ev.target_id].filter(Boolean).join(':') || '-';
                  const actor = ev.actor_email || ev.actor || '-';
                  const when = ev.created_at || ev.timestamp;
                  return (
                    <tr key={ev.id || `${ev.action}-${idx}`}>
                      <td className="px-4 py-3 text-slate-300 whitespace-nowrap">
                        {formatDate(when)}
                      </td>
                      <td className="px-4 py-3 text-slate-300">{actor}</td>
                      <td className="px-4 py-3 font-mono text-xs text-slate-200">{ev.action}</td>
                      <td className="px-4 py-3 text-slate-300 font-mono text-xs break-all">
                        {target}
                      </td>
                      <td className="px-4 py-3">
                        {ev.result ? (
                          <StatusPill label={ev.result} />
                        ) : (
                          <span className="text-slate-500">-</span>
                        )}
                      </td>
                      <td className="px-4 py-3 text-slate-400 font-mono text-xs">{ev.ip || '-'}</td>
                      <td className="px-4 py-3 text-slate-400 font-mono text-xs break-all">
                        {ev.request_id || '-'}
                      </td>
                    </tr>
                  );
                })}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

function UsersPage() {
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<Notice | null>(null);

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [role, setRole] = useState<Role>('user');

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.listUsers();
      setUsers(res.items || []);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to load users.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function handleCreate(e: FormEvent) {
    e.preventDefault();
    setNotice(null);
    try {
      await api.createUser({ email, password, role });
      setEmail('');
      setPassword('');
      setRole('user');
      setNotice({ kind: 'success', message: 'User created.' });
      await load();
    } catch (err) {
      setNotice({
        kind: 'error',
        message: err instanceof ApiError ? err.message : 'Failed to create user.',
      });
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h2 className="text-2xl font-semibold text-white">Users</h2>
          <p className="text-sm text-slate-400 mt-1">Manage TigerOS users. Admin access only.</p>
        </div>
        <button
          type="button"
          className="btn-secondary"
          onClick={() => void load()}
          disabled={loading}
        >
          {loading ? 'Refreshing...' : 'Refresh'}
        </button>
      </div>

      <Banner notice={notice} onDismiss={() => setNotice(null)} />
      {error && <Banner notice={{ kind: 'error', message: error }} />}

      <div className="grid gap-4 lg:grid-cols-[2fr_1fr]">
        <div className="card overflow-hidden">
          <div className="border-b border-slate-800 px-4 py-3">
            <h3 className="font-medium text-white">Existing users</h3>
          </div>
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-800 text-sm">
              <thead className="bg-slate-950/60 text-left text-slate-400">
                <tr>
                  <th className="px-4 py-3 font-medium">Email</th>
                  <th className="px-4 py-3 font-medium">Role</th>
                  <th className="px-4 py-3 font-medium">ID</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800">
                {loading && (
                  <tr>
                    <td className="px-4 py-10 text-center text-slate-400" colSpan={3}>
                      Loading users...
                    </td>
                  </tr>
                )}
                {!loading && users.length === 0 && !error && (
                  <tr>
                    <td className="px-4 py-10 text-center text-slate-400" colSpan={3}>
                      No users found.
                    </td>
                  </tr>
                )}
                {!loading &&
                  users.map((u) => (
                    <tr key={u.id}>
                      <td className="px-4 py-3 text-slate-200">{u.email}</td>
                      <td className="px-4 py-3">
                        <span
                          className={`inline-flex rounded-full border px-2.5 py-0.5 text-xs font-medium ${u.role === 'admin' ? 'bg-brand-950/50 text-brand-100 border-brand-800' : 'bg-slate-800 text-slate-300 border-slate-700'}`}
                        >
                          {u.role}
                        </span>
                      </td>
                      <td className="px-4 py-3 font-mono text-xs text-slate-400 break-all">
                        {u.id}
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>
        </div>

        <div className="card p-4">
          <h3 className="font-medium text-white mb-1">Create user</h3>
          <p className="text-xs text-slate-400 mb-4">Creates a new TigerOS user.</p>
          <form
            className="space-y-3"
            onSubmit={(e) => {
              e.preventDefault();
              void handleCreate(e);
            }}
          >
            <Field label="Email" htmlFor="new-user-email">
              <input
                id="new-user-email"
                type="email"
                className="input"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="user@example.com"
                required
              />
            </Field>
            <Field label="Password" htmlFor="new-user-password">
              <input
                id="new-user-password"
                type="password"
                className="input"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                minLength={8}
                required
              />
            </Field>
            <Field label="Role" htmlFor="new-user-role">
              <select
                id="new-user-role"
                className="input"
                value={role}
                onChange={(e) => setRole(e.target.value as Role)}
              >
                <option value="user">user</option>
                <option value="admin">admin</option>
              </select>
            </Field>
            <button type="submit" className="btn-primary w-full">
              Create user
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}

export default function App() {
  const [user, setUser] = useState<User | null>(null);
  const [authChecked, setAuthChecked] = useState(false);
  const [page, setPage] = useState<Page>('apps');
  const [navNotice, setNavNotice] = useState<Notice | null>(null);
  const [loggingOut, setLoggingOut] = useState(false);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const me = await api.me();
        if (!cancelled) {
          setUser(me);
        }
      } catch {
        // Not authenticated or API unavailable - show login.
        if (!cancelled) {
          setUser(null);
          setCsrfToken(null);
        }
      } finally {
        if (!cancelled) setAuthChecked(true);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const isAdmin = user?.role === 'admin';

  const navItems = useMemo(() => {
    const items: Array<{ id: Page; label: string; adminOnly?: boolean }> = [
      { id: 'apps', label: 'Apps' },
      { id: 'audit', label: 'Audit', adminOnly: true },
      { id: 'users', label: 'Users', adminOnly: true },
    ];
    return items.filter((i) => !i.adminOnly || isAdmin);
  }, [isAdmin]);

  useEffect(() => {
    // Guard against landing on an admin page when role is not admin.
    if (!isAdmin && (page === 'audit' || page === 'users')) {
      setPage('apps');
    }
  }, [isAdmin, page]);

  async function handleLogout() {
    setLoggingOut(true);
    setNavNotice(null);
    try {
      await api.logout();
    } catch (err) {
      // Even if logout fails server-side, clear local session state.
      setNavNotice({
        kind: 'error',
        message:
          err instanceof ApiError
            ? `Logout request failed: ${err.message}. Local session cleared.`
            : 'Logout request failed. Local session cleared.',
      });
    } finally {
      setCsrfToken(null);
      setUser(null);
      setPage('apps');
      setLoggingOut(false);
    }
  }

  if (!authChecked) {
    return (
      <div className="min-h-screen bg-slate-950 flex items-center justify-center text-slate-300">
        <div className="flex items-center gap-3">
          <span
            className="h-2.5 w-2.5 rounded-full bg-brand-500 animate-pulse"
            aria-hidden="true"
          />
          <span>Loading TigerOS...</span>
        </div>
      </div>
    );
  }

  if (!user) {
    return (
      <LoginScreen
        onAuthenticated={(u) => {
          setUser(u);
          setPage('apps');
        }}
      />
    );
  }

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100">
      <header className="border-b border-slate-800 bg-slate-950/90 backdrop-blur">
        <div className="mx-auto flex max-w-7xl flex-col gap-3 px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <div className="flex items-center gap-4">
            <div className="flex items-center gap-2">
              <div
                className="flex h-9 w-9 items-center justify-center rounded-lg bg-brand-600 text-white font-bold"
                aria-hidden="true"
              >
                T
              </div>
              <div>
                <div className="text-lg font-semibold leading-tight text-white">TigerOS</div>
                <div className="text-xs text-slate-400">Control panel</div>
              </div>
            </div>
            <nav className="flex items-center gap-1 ml-2" aria-label="Primary">
              {navItems.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => setPage(item.id)}
                  className={`rounded-md px-3 py-2 text-sm font-medium transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-brand-500 ${
                    page === item.id
                      ? 'bg-slate-800 text-white'
                      : 'text-slate-300 hover:bg-slate-900 hover:text-white'
                  }`}
                  aria-current={page === item.id ? 'page' : undefined}
                >
                  {item.label}
                </button>
              ))}
            </nav>
          </div>

          <div className="flex items-center gap-3">
            <div className="text-right">
              <div className="text-sm text-slate-200">{user.email}</div>
              <div className="flex items-center justify-end gap-2 mt-0.5">
                <span
                  className={`inline-flex rounded-full border px-2 py-0.5 text-[11px] font-medium uppercase tracking-wide ${
                    user.role === 'admin'
                      ? 'bg-brand-950/50 text-brand-100 border-brand-800'
                      : 'bg-slate-800 text-slate-300 border-slate-700'
                  }`}
                >
                  {user.role}
                </span>
              </div>
            </div>
            <button
              type="button"
              className="btn-secondary"
              onClick={() => void handleLogout()}
              disabled={loggingOut}
            >
              {loggingOut ? 'Signing out...' : 'Sign out'}
            </button>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-7xl px-4 py-6 sm:px-6">
        {navNotice && (
          <div className="mb-4">
            <Banner notice={navNotice} onDismiss={() => setNavNotice(null)} />
          </div>
        )}
        {page === 'apps' && <AppsPage isAdmin={isAdmin} />}
        {page === 'audit' && isAdmin && <AuditPage />}
        {page === 'users' && isAdmin && <UsersPage />}
      </main>

      <footer className="border-t border-slate-900 px-4 py-4 text-center text-xs text-slate-500">
        TigerOS &mdash; self-hosted application platform. Managed workloads run with resource
        limits; container isolation is not a complete hostile-multi-tenant boundary.
      </footer>
    </div>
  );
}
