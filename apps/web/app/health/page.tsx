type HealthResponse = {
  status: string;
  mysql: string;
  redis: string;
};

async function getHealth(): Promise<HealthResponse | null> {
  const apiUrl = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

  try {
    const response = await fetch(`${apiUrl}/health`, {
      cache: 'no-store',
    });

    if (!response.ok) {
      return null;
    }

    return response.json();
  } catch {
    return null;
  }
}

function StatusRow({ label, value }: { label: string; value: string }) {
  const healthy = value === 'ok';

  return (
    <div className="flex items-center justify-between border-b border-line py-4 last:border-b-0">
      <span className="text-sm font-medium text-slate-700">{label}</span>
      <span
        className={`rounded-md px-3 py-1 text-sm font-semibold ${
          healthy ? 'bg-emerald-100 text-emerald-800' : 'bg-red-100 text-red-800'
        }`}
      >
        {value}
      </span>
    </div>
  );
}

export default async function HealthPage() {
  const health = await getHealth();

  return (
    <main className="min-h-screen bg-panel px-6 py-10">
      <section className="mx-auto max-w-3xl">
        <h1 className="text-3xl font-semibold text-ink">Environment Health</h1>
        <p className="mt-2 text-slate-700">
          Phase 0 runtime connection status.
        </p>

        <div className="mt-8 rounded-lg border border-line bg-white px-6">
          <StatusRow label="API" value={health?.status || 'error'} />
          <StatusRow label="MySQL" value={health?.mysql || 'error'} />
          <StatusRow label="Redis" value={health?.redis || 'error'} />
        </div>
      </section>
    </main>
  );
}
