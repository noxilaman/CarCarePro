import Link from 'next/link';

export default function HomePage() {
  return (
    <main className="min-h-screen bg-panel">
      <section className="mx-auto flex min-h-screen max-w-5xl flex-col justify-center px-6 py-12">
        <div className="max-w-2xl">
          <p className="mb-4 text-sm font-semibold uppercase tracking-wide text-accent">
            Multi-Branch Platform
          </p>
          <h1 className="text-4xl font-semibold text-ink sm:text-5xl">
            Automotive Service SaaS
          </h1>
          <p className="mt-5 text-xl text-slate-700">
            Phase 0 Environment Ready
          </p>
          <div className="mt-8 flex flex-wrap gap-3">
            <Link
              href="/health"
              className="rounded-md bg-accent px-4 py-2 text-sm font-medium text-white"
            >
              Health
            </Link>
            <Link
              href="/dashboard"
              className="rounded-md border border-line px-4 py-2 text-sm font-medium text-ink"
            >
              Dashboard
            </Link>
          </div>
        </div>
      </section>
    </main>
  );
}
