const navItems = [
  'Dashboard',
  'Check-in',
  'Bookings',
  'Jobs',
  'Services',
  'Work Zones',
  'Technicians',
  'Settings',
];

const statusTiles = [
  { label: 'Open jobs', value: '24', detail: '8 active now' },
  { label: 'Bookings today', value: '17', detail: '3 waiting check-in' },
  { label: 'QC pending', value: '5', detail: '2 need owner review' },
  { label: 'Avg. cycle time', value: '2h 18m', detail: 'today so far' },
];

const jobs = [
  {
    id: 'JOB-1042',
    customer: 'Suda K.',
    vehicle: 'Toyota Camry',
    service: 'Premium wash, coating',
    status: 'In service',
    zone: 'Coating bay',
    tone: 'accent',
  },
  {
    id: 'JOB-1041',
    customer: 'Anan P.',
    vehicle: 'Honda Civic',
    service: 'Oil change',
    status: 'QC',
    zone: 'QC point',
    tone: 'signal',
  },
  {
    id: 'JOB-1040',
    customer: 'Mali S.',
    vehicle: 'Isuzu D-Max',
    service: 'Inspection',
    status: 'Waiting',
    zone: 'Reception',
    tone: 'neutral',
  },
];

const workZones = [
  { name: 'Wash bay', active: 6, capacity: 8 },
  { name: 'Repair bay', active: 4, capacity: 6 },
  { name: 'Coating bay', active: 3, capacity: 4 },
  { name: 'QC point', active: 5, capacity: 5 },
];

const bookings = [
  { time: '09:30', customer: 'Narin Auto', service: 'Fleet inspection' },
  { time: '10:15', customer: 'Suda K.', service: 'Premium wash' },
  { time: '11:00', customer: 'Anan P.', service: 'Oil change' },
  { time: '13:30', customer: 'Mali S.', service: 'Repair estimate' },
];

function StatusPill({ tone, children }: { tone: string; children: string }) {
  const classes =
    tone === 'accent'
      ? 'bg-teal-50 text-accent ring-teal-200'
      : tone === 'signal'
        ? 'bg-orange-50 text-signal ring-orange-200'
        : 'bg-slate-100 text-slate-700 ring-slate-200';

  return (
    <span
      className={`inline-flex items-center rounded-full px-2.5 py-1 text-xs font-semibold ring-1 ${classes}`}
    >
      {children}
    </span>
  );
}

export default function DashboardPage() {
  return (
    <main className="min-h-screen bg-panel text-ink">
      <div className="flex min-h-screen">
        <aside className="hidden w-64 shrink-0 border-r border-line bg-white md:block">
          <div className="border-b border-line px-5 py-5">
            <p className="text-sm font-semibold text-ink">Service Ops</p>
            <p className="mt-1 text-xs font-medium text-slate-500">
              Car Care Pro
            </p>
          </div>

          <nav className="px-3 py-4">
            <div className="space-y-1">
              {navItems.map((item) => {
                const active = item === 'Dashboard';

                return (
                  <a
                    key={item}
                    href="#"
                    className={`block rounded-md px-3 py-2 text-sm font-medium transition-colors ${
                      active
                        ? 'bg-teal-50 text-accent'
                        : 'text-slate-700 hover:bg-panel hover:text-ink'
                    }`}
                  >
                    {item}
                  </a>
                );
              })}
            </div>
          </nav>
        </aside>

        <section className="min-w-0 flex-1">
          <header className="border-b border-line bg-white">
            <div className="flex flex-col gap-4 px-5 py-5 lg:flex-row lg:items-center lg:justify-between lg:px-8">
              <div>
                <div className="flex flex-wrap items-center gap-2">
                  <h1 className="text-2xl font-semibold tracking-normal text-ink">
                    Dashboard
                  </h1>
                  <span className="rounded-md bg-panel px-2.5 py-1 text-xs font-semibold text-slate-700 ring-1 ring-line">
                    All branches
                  </span>
                </div>
                <p className="mt-2 max-w-3xl text-sm leading-6 text-slate-600">
                  Operational status for bookings, jobs, work zones, and QC.
                </p>
              </div>

              <div className="flex flex-wrap gap-2">
                <button className="rounded-md border border-line bg-white px-4 py-2 text-sm font-medium text-ink transition-colors hover:bg-panel focus:outline-none focus:ring-4 focus:ring-teal-100">
                  Change branch
                </button>
                <button className="rounded-md bg-accent px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-teal-800 focus:outline-none focus:ring-4 focus:ring-teal-100">
                  New check-in
                </button>
              </div>
            </div>
          </header>

          <div className="space-y-5 px-5 py-5 lg:px-8">
            <section className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
              {statusTiles.map((tile) => (
                <div
                  key={tile.label}
                  className="rounded-lg border border-line bg-white p-5"
                >
                  <p className="text-sm font-medium text-slate-600">
                    {tile.label}
                  </p>
                  <p className="mt-3 text-2xl font-semibold text-ink">
                    {tile.value}
                  </p>
                  <p className="mt-1 text-sm text-slate-500">{tile.detail}</p>
                </div>
              ))}
            </section>

            <section className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_360px]">
              <div className="rounded-lg border border-line bg-white">
                <div className="flex items-center justify-between border-b border-line px-5 py-4">
                  <div>
                    <h2 className="text-base font-semibold text-ink">
                      Active jobs
                    </h2>
                    <p className="mt-1 text-sm text-slate-500">
                      Current work moving through branch operations.
                    </p>
                  </div>
                  <button className="rounded-md border border-line bg-white px-3 py-2 text-sm font-medium text-ink transition-colors hover:bg-panel focus:outline-none focus:ring-4 focus:ring-teal-100">
                    View jobs
                  </button>
                </div>

                <div className="divide-y divide-line">
                  {jobs.map((job) => (
                    <div
                      key={job.id}
                      className="grid gap-3 px-5 py-4 lg:grid-cols-[120px_minmax(0,1fr)_150px_120px]"
                    >
                      <div>
                        <p className="text-sm font-semibold text-ink">
                          {job.id}
                        </p>
                        <p className="mt-1 text-xs text-slate-500">
                          {job.zone}
                        </p>
                      </div>

                      <div className="min-w-0">
                        <p className="truncate text-sm font-semibold text-ink">
                          {job.customer}
                        </p>
                        <p className="mt-1 truncate text-sm text-slate-600">
                          {job.vehicle} - {job.service}
                        </p>
                      </div>

                      <div>
                        <StatusPill tone={job.tone}>{job.status}</StatusPill>
                      </div>

                      <div className="text-left lg:text-right">
                        <button className="rounded-md border border-line bg-white px-3 py-2 text-sm font-medium text-ink transition-colors hover:bg-panel focus:outline-none focus:ring-4 focus:ring-teal-100">
                          Open job
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              </div>

              <div className="space-y-5">
                <div className="rounded-lg border border-line bg-white">
                  <div className="border-b border-line px-5 py-4">
                    <h2 className="text-base font-semibold text-ink">
                      Work zones
                    </h2>
                    <p className="mt-1 text-sm text-slate-500">
                      Load by station.
                    </p>
                  </div>
                  <div className="space-y-4 p-5">
                    {workZones.map((zone) => {
                      const percent = Math.round(
                        (zone.active / zone.capacity) * 100,
                      );

                      return (
                        <div key={zone.name}>
                          <div className="flex items-center justify-between gap-3">
                            <p className="text-sm font-medium text-ink">
                              {zone.name}
                            </p>
                            <p className="text-sm text-slate-600">
                              {zone.active}/{zone.capacity}
                            </p>
                          </div>
                          <div className="mt-2 h-2 rounded-full bg-slate-100">
                            <div
                              className={`h-2 rounded-full ${
                                percent >= 100 ? 'bg-signal' : 'bg-accent'
                              }`}
                              style={{ width: `${Math.min(percent, 100)}%` }}
                            />
                          </div>
                        </div>
                      );
                    })}
                  </div>
                </div>

                <div className="rounded-lg border border-line bg-white">
                  <div className="border-b border-line px-5 py-4">
                    <h2 className="text-base font-semibold text-ink">
                      Today&apos;s bookings
                    </h2>
                    <p className="mt-1 text-sm text-slate-500">
                      Next scheduled arrivals.
                    </p>
                  </div>
                  <div className="divide-y divide-line">
                    {bookings.map((booking) => (
                      <div
                        key={`${booking.time}-${booking.customer}`}
                        className="flex gap-4 px-5 py-3"
                      >
                        <p className="w-12 shrink-0 text-sm font-semibold text-ink">
                          {booking.time}
                        </p>
                        <div className="min-w-0">
                          <p className="truncate text-sm font-medium text-ink">
                            {booking.customer}
                          </p>
                          <p className="mt-1 truncate text-sm text-slate-500">
                            {booking.service}
                          </p>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            </section>
          </div>
        </section>
      </div>
    </main>
  );
}
