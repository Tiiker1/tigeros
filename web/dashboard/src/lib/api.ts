export type Role = 'admin' | 'user';

export type User = {
  id: string;
  email: string;
  role: Role;
};

export type AuthResponse = {
  user: User;
  csrf_token: string;
};

export type AppStatus = {
  state: string;
  health?: string;
};

export type App = {
  id: string;
  name: string;
  image: string;
  cpu_millis: number;
  memory_mb: number;
  desired_state: string;
  runtime_id?: string;
  status: AppStatus;
  created_at: string;
};

export type AppsResponse = { items: App[] };

export type AuditEvent = {
  id?: string;
  actor?: string;
  actor_email?: string;
  action: string;
  target?: string;
  target_type?: string;
  target_id?: string;
  result?: string;
  ip?: string;
  request_id?: string;
  created_at?: string;
  timestamp?: string;
  details?: Record<string, unknown>;
};

export type AuditResponse = { items: AuditEvent[] };

export type UsersResponse = { items: User[] };

export type CreateAppInput = {
  name: string;
  image: string;
  env: Record<string, string>;
  cpu_millis: number;
  memory_mb: number;
  restart_policy: string;
};

export type ApiErrorBody = {
  error?: {
    code?: string;
    message?: string;
  };
};

export class ApiError extends Error {
  status: number;
  code?: string;

  constructor(status: number, message: string, code?: string) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
  }
}

const API_BASE =
  (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, '') ?? '';

let csrfToken: string | null = null;

export function setCsrfToken(token: string | null) {
  csrfToken = token;
}

export function getCsrfToken() {
  return csrfToken;
}

function isMutating(method: string) {
  return !['GET', 'HEAD', 'OPTIONS'].includes(method.toUpperCase());
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const method = (options.method ?? 'GET').toUpperCase();
  const headers = new Headers(options.headers);

  if (options.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  if (isMutating(method) && csrfToken) {
    headers.set('X-CSRF-Token', csrfToken);
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    method,
    headers,
    credentials: 'include',
  });

  if (res.status === 204) {
    return undefined as T;
  }

  const text = await res.text();
  let data: unknown = undefined;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = undefined;
    }
  }

  if (!res.ok) {
    const body = data as ApiErrorBody | undefined;
    const message =
      body?.error?.message ||
      (res.status === 401
        ? 'Authentication required.'
        : res.status === 403
          ? 'You do not have permission to perform this action.'
          : `Request failed (${res.status}).`);
    throw new ApiError(res.status, message, body?.error?.code);
  }

  return data as T;
}

export const api = {
  login(email: string, password: string) {
    return request<AuthResponse>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
  },
  setup(email: string, password: string) {
    return request<AuthResponse>('/api/v1/auth/setup', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
  },
  logout() {
    return request<void>('/api/v1/auth/logout', { method: 'POST' });
  },
  me() {
    return request<User>('/api/v1/auth/me');
  },
  listApps() {
    return request<AppsResponse>('/api/v1/apps');
  },
  createApp(input: CreateAppInput) {
    return request<App>('/api/v1/apps', { method: 'POST', body: JSON.stringify(input) });
  },
  startApp(id: string) {
    return request<App>(`/api/v1/apps/${encodeURIComponent(id)}/start`, { method: 'POST' });
  },
  stopApp(id: string) {
    return request<App>(`/api/v1/apps/${encodeURIComponent(id)}/stop`, { method: 'POST' });
  },
  restartApp(id: string) {
    return request<App>(`/api/v1/apps/${encodeURIComponent(id)}/restart`, { method: 'POST' });
  },
  deleteApp(id: string) {
    return request<void>(`/api/v1/apps/${encodeURIComponent(id)}`, { method: 'DELETE' });
  },
  getLogs(id: string, lines = 100) {
    return request<{ lines: string[] }>(
      `/api/v1/apps/${encodeURIComponent(id)}/logs?lines=${lines}`,
    );
  },
  listAudit() {
    return request<AuditResponse>('/api/v1/audit');
  },
  listUsers() {
    return request<UsersResponse>('/api/v1/users');
  },
  createUser(input: { email: string; password: string; role: Role }) {
    return request<User>('/api/v1/users', {
      method: 'POST',
      body: JSON.stringify(input),
    });
  },
};
