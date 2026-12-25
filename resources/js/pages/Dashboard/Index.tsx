import { Head, Link, useForm, usePage } from '@inertiajs/react';
import {
    ArrowRight,
    BarChart3,
    CheckCircle2,
    ClipboardPaste,
    Globe,
    Link2,
    Loader2,
    Lock,
    MousePointerClick,
    QrCode,
    Sparkles,
    X,
} from 'lucide-react';
import { useState } from 'react';
import { ClickTimelineChart } from '../../components/AnalyticsCharts';
import CopyButton from '../../components/CopyButton';
import { CountryBadge } from '../../components/CountryBadge';
import LinkResultCard from '../../components/LinkResultCard';
import LinkResultSkeleton from '../../components/LinkResultSkeleton';
import QRCodeModal from '../../components/QRCodeModal';
import StatusBadge from '../../components/StatusBadge';
import AppLayout from '../../layouts/AppLayout';
import type { ClickTimelinePoint, LinkItem, SharedProps, VisitOverview } from '../../types';

interface Summary {
    totalLinks: number;
    activeLinks: number;
    totalClicks: number;
    clicks7d: number;
    protectedLinks: number;
}

interface Props {
    summary: Summary;
    topLinks: LinkItem[];
    recentLinks: LinkItem[];
    visitOverview: VisitOverview | null;
    clickTrend: ClickTimelinePoint[];
}

export default function DashboardIndex({ summary, topLinks, recentLinks, visitOverview, clickTrend }: Props) {
    const page = usePage<SharedProps>();
    const latestLink = page.flash?.latestLink as LinkItem | undefined;
    const displayHost = (page.props.appUrl || 'shortify.app').replace(/^https?:\/\//i, '').replace(/\/+$/, '');
    const [qrLink, setQrLink] = useState<LinkItem | null>(null);

    const { data, setData, post, processing, errors, reset, transform } = useForm({
        original_url: '',
        slug: '',
    });

    const normalizedAliasPreview = data.slug.trim().toLowerCase();

    async function handlePaste() {
        try {
            const text = await navigator.clipboard.readText();
            if (text.trim()) {
                setData('original_url', text.trim());
            }
        } catch {
            // Clipboard permission denied or unavailable.
        }
    }

    function submitQuickCreate(event: React.FormEvent) {
        event.preventDefault();
        transform((current) => ({
            original_url: current.original_url.trim(),
            slug: current.slug.trim() || null,
        }));
        post('/links', {
            preserveScroll: true,
            onSuccess: () => reset(),
        });
    }

    return (
        <AppLayout>
            <Head title="Dashboard" />

            <div className="space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">Dashboard</h1>
                        <p className="text-sm text-slate-500 dark:text-slate-400">
                            Overview of your short links, visitor analytics, and quick URL / QR code creation.
                        </p>
                    </div>
                    <Link
                        href="/links"
                        className="inline-flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-4 py-2 text-sm font-medium text-slate-700 transition hover:bg-slate-50 active:scale-[0.98] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                    >
                        <span>Manage All Links</span>
                        <ArrowRight className="size-4" />
                    </Link>
                </div>

                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 transition hover:-translate-y-0.5 hover:shadow-md dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center justify-between text-slate-500 dark:text-slate-400">
                            <span className="text-xs font-medium uppercase">Total Links</span>
                            <Link2 className="size-4 text-indigo-600 dark:text-indigo-400" />
                        </div>
                        <p className="mt-2 text-2xl font-bold text-slate-900 dark:text-white">{summary.totalLinks}</p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 transition hover:-translate-y-0.5 hover:shadow-md dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center justify-between text-slate-500 dark:text-slate-400">
                            <span className="text-xs font-medium uppercase">Active Links</span>
                            <CheckCircle2 className="size-4 text-emerald-600 dark:text-emerald-400" />
                        </div>
                        <p className="mt-2 text-2xl font-bold text-slate-900 dark:text-white">{summary.activeLinks}</p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 transition hover:-translate-y-0.5 hover:shadow-md dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center justify-between text-slate-500 dark:text-slate-400">
                            <span className="text-xs font-medium uppercase">Total Clicks</span>
                            <MousePointerClick className="size-4 text-sky-600 dark:text-sky-400" />
                        </div>
                        <p className="mt-2 text-2xl font-bold text-slate-900 dark:text-white">{summary.totalClicks}</p>
                        <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                            {summary.clicks7d} in last 7 days
                        </p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 transition hover:-translate-y-0.5 hover:shadow-md dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center justify-between text-slate-500 dark:text-slate-400">
                            <span className="text-xs font-medium uppercase">Password Protected</span>
                            <Lock className="size-4 text-amber-600 dark:text-amber-400" />
                        </div>
                        <p className="mt-2 text-2xl font-bold text-slate-900 dark:text-white">
                            {summary.protectedLinks}
                        </p>
                    </div>
                </div>

                <div className="relative overflow-hidden rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900">
                    {processing && (
                        <div className="pointer-events-none absolute inset-x-0 top-0 h-1 overflow-hidden bg-indigo-100/70 dark:bg-indigo-950">
                            <div className="animate-progress-indeterminate h-full rounded-full" />
                        </div>
                    )}

                    <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                        Quick Create Short Link &amp; QR Code
                    </h2>
                    <form onSubmit={submitQuickCreate} className="mt-4">
                        <div className="space-y-3">
                            <div className="grid gap-3 md:grid-cols-[1fr_240px_auto]">
                                <div>
                                    <div className="relative">
                                        <Link2 className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-slate-400" />
                                        <input
                                            name="original_url"
                                            type="url"
                                            required
                                            aria-label="Destination URL"
                                            value={data.original_url}
                                            disabled={processing}
                                            onChange={(e) => setData('original_url', e.target.value)}
                                            placeholder="https://example.com/your-long-url"
                                            className="w-full rounded-xl border border-slate-300 bg-white py-2.5 pr-20 pl-10 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none disabled:opacity-70 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                        />
                                        {data.original_url ? (
                                            <button
                                                type="button"
                                                disabled={processing}
                                                onClick={() => setData('original_url', '')}
                                                aria-label="Clear URL"
                                                className="absolute top-1/2 right-2.5 -translate-y-1/2 rounded-lg p-1 text-slate-400 transition hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-200"
                                            >
                                                <X className="size-4" />
                                            </button>
                                        ) : (
                                            <button
                                                type="button"
                                                disabled={processing}
                                                onClick={handlePaste}
                                                className="absolute top-1/2 right-2 -translate-y-1/2 inline-flex items-center gap-1 rounded-lg bg-slate-100 px-2 py-1 text-xs font-medium text-slate-600 transition hover:bg-indigo-50 hover:text-indigo-700 active:scale-95 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-indigo-950/70 dark:hover:text-indigo-300"
                                            >
                                                <ClipboardPaste className="size-3.5" />
                                                <span>Paste</span>
                                            </button>
                                        )}
                                    </div>
                                    {errors.original_url && (
                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">
                                            {errors.original_url}
                                        </p>
                                    )}
                                </div>

                                <div>
                                    <input
                                        name="slug"
                                        type="text"
                                        aria-label="Optional alias"
                                        value={data.slug}
                                        disabled={processing}
                                        onChange={(e) => setData('slug', e.target.value)}
                                        placeholder="Optional alias"
                                        className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none disabled:opacity-70 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                    />
                                    {normalizedAliasPreview && (
                                        <p className="mt-1 truncate text-[11px] text-slate-500 dark:text-slate-400">
                                            Preview:{' '}
                                            <span className="font-mono font-medium text-indigo-600 dark:text-indigo-400">
                                                {displayHost}/{normalizedAliasPreview}
                                            </span>
                                        </p>
                                    )}
                                    {errors.slug && (
                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.slug}</p>
                                    )}
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="inline-flex h-[42px] items-center justify-center gap-2 rounded-xl bg-indigo-600 px-5 text-sm font-semibold text-white shadow-xs transition hover:bg-indigo-700 active:scale-[0.98] disabled:cursor-wait disabled:opacity-80"
                                >
                                    {processing ? (
                                        <>
                                            <Loader2 className="size-4 animate-spin" />
                                            <span>Shortening...</span>
                                        </>
                                    ) : (
                                        <>
                                            <Sparkles className="size-4" />
                                            <span>Shorten</span>
                                        </>
                                    )}
                                </button>
                            </div>
                        </div>
                    </form>
                </div>

                {processing ? (
                    <LinkResultSkeleton />
                ) : (
                    latestLink && <LinkResultCard key={latestLink.id} link={latestLink} autoScroll />
                )}

                <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div>
                            <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                                7-Day Link Click Trend
                            </h2>
                            <p className="text-xs text-slate-500 dark:text-slate-400">
                                Human clicks and unique visitors across all your links over the past 7 days.
                            </p>
                        </div>
                        <span className="rounded-xl bg-indigo-50 px-3 py-1 text-xs font-semibold text-indigo-700 dark:bg-indigo-950/60 dark:text-indigo-300">
                            {summary.clicks7d} clicks (7d)
                        </span>
                    </div>
                    <ClickTimelineChart points={clickTrend} emptyMessage="No human link clicks in the last 7 days." />
                </div>

                {visitOverview && (
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-4 dark:border-slate-800">
                            <div className="flex items-center gap-2.5">
                                <div className="flex size-9 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600 dark:bg-indigo-950/70 dark:text-indigo-400">
                                    <Globe className="size-5" />
                                </div>
                                <div>
                                    <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                                        Website Visits &amp; Top Countries
                                    </h2>
                                    <p className="text-xs text-slate-500 dark:text-slate-400">
                                        {visitOverview.total_visits} total visits · {visitOverview.unique_visitors}{' '}
                                        unique visitors · {visitOverview.country_count} countries detected
                                    </p>
                                </div>
                            </div>
                            <Link
                                href="/visitors"
                                className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-xs font-semibold text-slate-700 transition hover:bg-slate-100 active:scale-[0.98] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                            >
                                <span>View Visitor Logs</span>
                                <ArrowRight className="size-3.5" />
                            </Link>
                        </div>

                        {visitOverview.top_countries.length === 0 ? (
                            <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">
                                No website visits recorded yet.
                            </p>
                        ) : (
                            <div className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                                {visitOverview.top_countries.map((country) => (
                                    <div
                                        key={country.country_code}
                                        className="flex items-center justify-between gap-3 rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2.5 text-sm dark:border-slate-800 dark:bg-slate-950"
                                    >
                                        <CountryBadge code={country.country_code} name={country.country_name} />
                                        <span className="shrink-0 text-xs font-semibold text-slate-700 dark:text-slate-300">
                                            {country.visits} ({country.percentage}%)
                                        </span>
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>
                )}

                <div className="grid gap-6 lg:grid-cols-2">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">Top Performing Links</h2>
                        {topLinks.length === 0 ? (
                            <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">No links created yet.</p>
                        ) : (
                            <div className="mt-4 divide-y divide-slate-100 dark:divide-slate-800">
                                {topLinks.map((item) => (
                                    <div key={item.id} className="flex items-center justify-between gap-3 py-3">
                                        <div className="min-w-0">
                                            <a
                                                href={item.short_url}
                                                target="_blank"
                                                rel="noreferrer"
                                                className="text-sm font-semibold text-indigo-600 hover:underline dark:text-indigo-400"
                                            >
                                                /{item.slug}
                                            </a>
                                            <p className="truncate text-xs text-slate-500 dark:text-slate-400">
                                                {item.original_url}
                                            </p>
                                        </div>
                                        <div className="flex shrink-0 items-center gap-2">
                                            <Link
                                                href={`/links/${item.id}`}
                                                aria-label={`Analytics ${item.slug}`}
                                                className="inline-flex items-center gap-1 rounded-lg bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-700 transition hover:bg-indigo-50 hover:text-indigo-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-indigo-950/60 dark:hover:text-indigo-300"
                                            >
                                                <BarChart3 className="size-3.5" />
                                                <span>{item.click_count} clicks</span>
                                            </Link>
                                            <button
                                                type="button"
                                                onClick={() => setQrLink(item)}
                                                aria-label={`QR ${item.slug}`}
                                                className="rounded-lg border border-slate-200 p-1.5 text-slate-600 transition hover:bg-slate-50 active:scale-95 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                                            >
                                                <QrCode className="size-4" />
                                            </button>
                                        </div>
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">Recent Links</h2>
                        {recentLinks.length === 0 ? (
                            <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">No links created yet.</p>
                        ) : (
                            <div className="mt-4 divide-y divide-slate-100 dark:divide-slate-800">
                                {recentLinks.map((item) => (
                                    <div key={item.id} className="flex items-center justify-between gap-3 py-3">
                                        <div className="min-w-0 space-y-1">
                                            <div className="flex items-center gap-2">
                                                <span className="truncate text-sm font-semibold text-slate-900 dark:text-slate-100">
                                                    {item.title || `/${item.slug}`}
                                                </span>
                                                <StatusBadge
                                                    isActive={item.is_active}
                                                    isExpired={item.is_expired}
                                                    isClickLimitReached={item.is_click_limit_reached}
                                                    hasPassword={item.has_password}
                                                />
                                            </div>
                                            <p className="truncate text-xs text-slate-500 dark:text-slate-400">
                                                {item.short_url}
                                            </p>
                                        </div>
                                        <div className="flex shrink-0 items-center gap-2">
                                            <CopyButton value={item.short_url} />
                                            <button
                                                type="button"
                                                onClick={() => setQrLink(item)}
                                                aria-label={`QR ${item.slug}`}
                                                className="rounded-lg border border-slate-200 p-1.5 text-slate-600 transition hover:bg-slate-50 active:scale-95 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                                            >
                                                <QrCode className="size-4" />
                                            </button>
                                        </div>
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>
                </div>
            </div>

            <QRCodeModal link={qrLink} onClose={() => setQrLink(null)} />
        </AppLayout>
    );
}
