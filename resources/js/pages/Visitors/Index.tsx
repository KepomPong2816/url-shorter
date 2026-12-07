import { Head, router } from '@inertiajs/react';
import { Calendar, Eye, Globe, Users } from 'lucide-react';
import { CountryBadge, DeviceLabel } from '../../components/CountryBadge';
import AppLayout from '../../layouts/AppLayout';
import type { VisitReport } from '../../types';

interface Props {
    report: VisitReport;
}

const rangeOptions = [
    { value: '24h', label: '24 Hours' },
    { value: '7d', label: '7 Days' },
    { value: '30d', label: '30 Days' },
    { value: 'all', label: 'All Time' },
];

export default function VisitorsIndex({ report }: Props) {
    const { filters, summary, countries, top_pages, devices, timeline, recent_visits } = report;
    const maxTimelineVisits = Math.max(1, ...timeline.map((t) => t.visits));
    const maxDeviceVisits = Math.max(1, ...devices.map((d) => d.visits));

    function updateFilter(nextRange: string, nextIncludeBots: boolean) {
        router.get(
            '/visitors',
            {
                range: nextRange,
                include_bots: nextIncludeBots ? 'true' : undefined,
            },
            { preserveState: true, replace: true },
        );
    }

    return (
        <AppLayout>
            <Head title="Website Visitor Logs" />
            <div className="space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">Website Visitor Logs</h1>
                        <p className="text-sm text-slate-500 dark:text-slate-400">
                            Monitor website visit counts and visitor country distribution in real time.
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-3">
                        <div className="inline-flex rounded-xl border border-slate-200 bg-white p-1 text-xs font-medium dark:border-slate-700 dark:bg-slate-900">
                            {rangeOptions.map((opt) => (
                                <button
                                    key={opt.value}
                                    type="button"
                                    onClick={() => updateFilter(opt.value, filters.include_bots)}
                                    className={`rounded-lg px-3 py-1.5 transition ${
                                        filters.range === opt.value
                                            ? 'bg-indigo-600 text-white shadow-2xs'
                                            : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white'
                                    }`}
                                >
                                    {opt.label}
                                </button>
                            ))}
                        </div>

                        <label className="inline-flex cursor-pointer items-center gap-2 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-medium text-slate-700 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200">
                            <input
                                type="checkbox"
                                checked={filters.include_bots}
                                onChange={(e) => updateFilter(filters.range, e.target.checked)}
                                className="size-4 rounded border-slate-300 text-indigo-600 dark:border-slate-700"
                            />
                            <span>Show Bots ({summary.bot_visits})</span>
                        </label>
                    </div>
                </div>

                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center justify-between text-slate-500 dark:text-slate-400">
                            <span className="text-xs font-medium uppercase">Total Visits</span>
                            <Eye className="size-4 text-indigo-600 dark:text-indigo-400" />
                        </div>
                        <p className="mt-2 text-2xl font-bold text-slate-900 dark:text-white">{summary.total_visits}</p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center justify-between text-slate-500 dark:text-slate-400">
                            <span className="text-xs font-medium uppercase">Unique Visitors</span>
                            <Users className="size-4 text-emerald-600 dark:text-emerald-400" />
                        </div>
                        <p className="mt-2 text-2xl font-bold text-slate-900 dark:text-white">
                            {summary.unique_visitors}
                        </p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center justify-between text-slate-500 dark:text-slate-400">
                            <span className="text-xs font-medium uppercase">Visits Today</span>
                            <Calendar className="size-4 text-sky-600 dark:text-sky-400" />
                        </div>
                        <p className="mt-2 text-2xl font-bold text-slate-900 dark:text-white">{summary.today_visits}</p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center justify-between text-slate-500 dark:text-slate-400">
                            <span className="text-xs font-medium uppercase">Countries</span>
                            <Globe className="size-4 text-amber-600 dark:text-amber-400" />
                        </div>
                        <p className="mt-2 text-2xl font-bold text-slate-900 dark:text-white">
                            {summary.country_count}
                        </p>
                    </div>
                </div>

                <div className="grid gap-6 lg:grid-cols-[1.2fr_1fr]">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">Visitors by Country</h2>
                        <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                            Country breakdown resolved from CDN/proxy headers or visitor IP geolocation.
                        </p>

                        {countries.length === 0 ? (
                            <p className="mt-6 text-sm text-slate-500 dark:text-slate-400">
                                No visits recorded in this period.
                            </p>
                        ) : (
                            <div className="mt-4 space-y-3">
                                {countries.map((item) => (
                                    <div key={item.country_code} className="space-y-1.5">
                                        <div className="flex items-center justify-between gap-2 text-sm">
                                            <CountryBadge code={item.country_code} name={item.country_name} />
                                            <div className="shrink-0 text-xs text-slate-600 dark:text-slate-400">
                                                <span className="font-semibold text-slate-900 dark:text-white">
                                                    {item.visits}
                                                </span>{' '}
                                                visits · {item.unique_visitors} unique ({item.percentage}%)
                                            </div>
                                        </div>
                                        <div className="h-2 overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                                            <div
                                                className="h-full rounded-full bg-indigo-600 dark:bg-indigo-500"
                                                style={{ width: `${Math.max(4, item.percentage)}%` }}
                                            />
                                        </div>
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>

                    <div className="space-y-6">
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                            <h2 className="text-base font-semibold text-slate-900 dark:text-white">Visit Trend</h2>
                            {timeline.length === 0 ? (
                                <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">
                                    No visit trend data available.
                                </p>
                            ) : (
                                <div className="mt-4 flex h-40 items-end gap-1.5 overflow-x-auto pt-4">
                                    {timeline.map((point) => {
                                        const heightPct = Math.max(
                                            8,
                                            Math.round((point.visits / maxTimelineVisits) * 100),
                                        );
                                        return (
                                            <div
                                                key={point.bucket}
                                                title={`${point.bucket}: ${point.visits} visits (${point.unique_visitors} unique)`}
                                                className="flex min-w-6 flex-1 flex-col items-center gap-1.5"
                                            >
                                                <span className="text-[10px] font-medium text-slate-500 dark:text-slate-400">
                                                    {point.visits}
                                                </span>
                                                <div className="flex h-24 w-full items-end">
                                                    <div
                                                        className="w-full rounded-t-md bg-indigo-500 transition hover:bg-indigo-600"
                                                        style={{ height: `${heightPct}%` }}
                                                    />
                                                </div>
                                                <span className="max-w-full truncate text-[10px] text-slate-400 dark:text-slate-500">
                                                    {point.bucket.length > 10
                                                        ? point.bucket.slice(11, 16)
                                                        : point.bucket.slice(5)}
                                                </span>
                                            </div>
                                        );
                                    })}
                                </div>
                            )}
                        </div>

                        <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                            <h2 className="text-base font-semibold text-slate-900 dark:text-white">Visitor Devices</h2>
                            {devices.length === 0 ? (
                                <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">
                                    No device data available.
                                </p>
                            ) : (
                                <div className="mt-4 space-y-2.5">
                                    {devices.map((dev) => (
                                        <div key={dev.device_type} className="space-y-1">
                                            <div className="flex items-center justify-between text-xs">
                                                <DeviceLabel deviceType={dev.device_type} />
                                                <span className="font-semibold text-slate-800 dark:text-slate-200">
                                                    {dev.visits}
                                                </span>
                                            </div>
                                            <div className="h-1.5 overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                                                <div
                                                    className="h-full rounded-full bg-emerald-500"
                                                    style={{
                                                        width: `${Math.max(6, Math.round((dev.visits / maxDeviceVisits) * 100))}%`,
                                                    }}
                                                />
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            )}
                        </div>
                    </div>
                </div>

                <div className="grid gap-6 lg:grid-cols-[1fr_1.6fr]">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">Top Pages</h2>
                        {top_pages.length === 0 ? (
                            <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">No page data available.</p>
                        ) : (
                            <div className="mt-4 divide-y divide-slate-100 dark:divide-slate-800">
                                {top_pages.map((pageItem) => (
                                    <div
                                        key={pageItem.path}
                                        className="flex items-center justify-between gap-3 py-2.5 text-sm"
                                    >
                                        <span className="truncate font-mono text-xs text-slate-700 dark:text-slate-300">
                                            {pageItem.path}
                                        </span>
                                        <span className="shrink-0 text-xs text-slate-500 dark:text-slate-400">
                                            <strong className="text-slate-900 dark:text-white">
                                                {pageItem.visits}
                                            </strong>{' '}
                                            · {pageItem.unique_visitors} unique
                                        </span>
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                            25 Most Recent Visits
                        </h2>
                        {recent_visits.length === 0 ? (
                            <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">No visits recorded yet.</p>
                        ) : (
                            <div className="mt-4 overflow-x-auto">
                                <table className="w-full text-left text-xs">
                                    <thead>
                                        <tr className="border-b border-slate-200 text-slate-500 dark:border-slate-800 dark:text-slate-400">
                                            <th className="py-2 pr-3 font-medium">Time</th>
                                            <th className="py-2 pr-3 font-medium">Country</th>
                                            <th className="py-2 pr-3 font-medium">Page</th>
                                            <th className="py-2 pr-3 font-medium">Device</th>
                                            <th className="py-2 font-medium">Referrer</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                                        {recent_visits.map((visit) => (
                                            <tr key={visit.id}>
                                                <td className="py-2.5 pr-3 whitespace-nowrap text-slate-500 dark:text-slate-400">
                                                    {new Date(visit.visited_at).toLocaleString('en-US')}
                                                </td>
                                                <td className="py-2.5 pr-3 whitespace-nowrap">
                                                    <CountryBadge code={visit.country_code} name={visit.country_name} />
                                                </td>
                                                <td className="max-w-44 truncate py-2.5 pr-3 font-mono text-slate-700 dark:text-slate-300">
                                                    {visit.path}
                                                </td>
                                                <td className="py-2.5 pr-3 whitespace-nowrap text-slate-600 dark:text-slate-400">
                                                    {visit.device_type} · {visit.browser}
                                                </td>
                                                <td className="max-w-36 truncate py-2.5 text-slate-500 dark:text-slate-400">
                                                    {visit.referer_host || 'Direct'}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        )}
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
