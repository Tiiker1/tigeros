import { useEffect, useState } from "react";

type HealthState =
  | { kind: "loading" }
  | { kind: "ok"; version: string; time: string }
  | { kind: "error"; message: string };

interface HealthResponse {
  status: string;
  service: string;
  version: string;
  time: string;
}

function App() {
  const [health, setHealth] = useState<HealthState>({ kind: "loading" });

  useEffect(() => {
    const controller = new AbortController();

    async function loadHealth() {
      try {
        const response = await fetch("/api/healthz", {
          signal: controller.signal,
          headers: { Accept: "application/json" },
        });

        if (!response.ok) {
          throw new Error(`API returned HTTP ${response.status}`);
        }

        const data = (await response.json()) as HealthResponse;
        if (data.status !== "ok") {
          throw new Error(`API reported status ${data.status}`);
        }

        setHealth({ kind: "ok", version: data.version, time: data.time });
      } catch (error) {
        if (controller.signal.aborted) {
          return;
        }
        setHealth({
          kind: "error",
          message: error instanceof Error ? error.message : "Unknown error",
        });
      }
    }

    void loadHealth();
    return () => controller.abort();
  }, []);

  return (
    <main className="mx-auto flex min-h-screen max-w-3xl items-center px-6 py-12">
      <section className="w-full rounded-xl border border-slate-800 bg-slate-900/60 p-8 shadow-lg">
        <p className="text-xs font-semibold uppercase tracking-[0.2em] text-sky-400">
          Development foundation
        </p>
        <h1 className="mt-3 text-3xl font-semibold tracking-tight">TigerOS</h1>
        <p className="mt-3 text-slate-300">
          The dashboard foundation is running. No hosting features are enabled yet.
        </p>

        <div className="mt-8 rounded-lg border border-slate-800 bg-slate-950/60 p-4">
          <h2 className="text-sm font-semibold text-slate-200">API health</h2>
          <HealthDetails state={health} />
        </div>
      </section>
    </main>
  );
}

function HealthDetails({ state }: { state: HealthState }) {
  if (state.kind === "loading") {
    return <p className="mt-2 text-sm text-slate-400">Checking API…</p>;
  }

  if (state.kind === "error") {
    return (
      <p className="mt-2 text-sm text-rose-300" role="alert">
        Unavailable: {state.message}
      </p>
    );
  }

  return (
    <dl className="mt-3 grid gap-2 text-sm sm:grid-cols-2">
      <div>
        <dt className="text-slate-500">Status</dt>
        <dd className="font-medium text-emerald-300">ok</dd>
      </div>
      <div>
        <dt className="text-slate-500">Version</dt>
        <dd className="font-medium text-slate-200">{state.version}</dd>
      </div>
      <div className="sm:col-span-2">
        <dt className="text-slate-500">Last check</dt>
        <dd className="font-medium text-slate-200">{state.time}</dd>
      </div>
    </dl>
  );
}

export default App;
