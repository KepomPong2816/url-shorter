import { Head, Link, router } from '@inertiajs/react';
import {
    ArrowLeft,
    Download,
    ExternalLink,
    Globe,
    Laptop,
    MapPin,
    MousePointerClick,
    QrCode,
    RefreshCw,
    ShieldAlert,
    Tag,
    Users,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import { BreakdownBars, ClickTimelineChart } from '../../components/AnalyticsCharts';
import CopyButton from '../../components/CopyButton';
import { CountryBadge } from '../../components/CountryBadge';
import LinkTargetsPanel from '../../components/LinkTargetsPanel';
import QRCodeModal from '../../components/QRCodeModal';
import StatusBadge from '../../components/StatusBadge';
import AppLayout from '../../layouts/AppLayout';
import { badgeClassForColor } from '../../lib/colors';
import type { LinkAnalyticsReport, LinkItem, LinkTargetItem } from '../../types';

interface Props {
    link: LinkItem;
    analytics: LinkAnalyticsReport;
    targets: LinkTargetItem[];
}

const rangeOptions = [
    { value: '24h', label: '24 Hours' },
    { value: '7d', label: '7 Days' },
    { value: '30d', label: '30 Days' },
    { value: '90d', label: '90 Days' },
    { value: 'all', label: 'All Time' },
];

export default function LinksShow({ link, analytics, targets }: Props) {
    const {
        filters,
        summary,
        timeline,
        countries,
        cities,
        targets: targetStats,
        devices,
        browsers,
        operating_systems,
        traffic_sources,
        top_referrers,
        utm_campaigns,
    } = analytics;

    const maxCityClicks = Math.max(1, ...cities.map((c) => c.clicks));

    const [qrOpen, setQrOpen] = useState(false);
    const [fetchingTitle, setFetchingTitle] = useState(false);
    const [fromDate, setFromDate] = useState(filters.from || '');
    const [toDate, setToDate] = useState(filters.to || '');

    useEffect(() => {
        setFromDate(filters.from || '');
        setToDate(filters.to || '');
    }, [filters.from, filters.to]);

    function applyFilter(nextRange: string, nextFrom: string, nextTo: string, nextExcludeBots: boolean) {
        const params: Record<string, string> = {
            range: nextRange,
            exclude_bots: nextExcludeBots ? 'true' : 'false',
        };
        if (nextRange === 'custom') {
            if (nextFrom) params.from = nextFrom;
            if (nextTo) params.to = nextTo;
        }

        router.get(`/links/${link.id}`, params, { preserveState: true, replace: true });
    }

    function handleCustomSubmit(event: React.FormEvent) {
        event.preventDefault();
        applyFilter('custom', fromDate, toDate, filters.exclude_bots);
    }

    function handleToggleStatus() {
        router.patch(`/links/${link.id}/status`, { is_active: !link.is_active }, { preserveScroll: true });
    }

    function handleFetchTitle() {
        router.post(
            `/links/${link.id}/metadata`,
            {},
            {
                preserveScroll: true,
                onStart: () => setFetchingTitle(true),
                onFinish: () => setFetchingTitle(false),
            },
        );
    }

    const exportParams = new URLSearchParams({
        range: filters.range,
        exclude_bots: filters.exclude_bots ? 'true' : 'false',
    });
    if (filters.range === 'custom') {
        if (filters.from) exportParams.set('from', filters.from);
        if (filters.to) exportParams.set('to', filters.to);
    }
    const exportHref = `/links/${link.id}/export?${exportParams.toString()}`;

    return (
        <AppLayout>
            <Head title={`Analytics · /${link.slug}`} />
            <div className="space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div className="space-y-2">
                        <Link
                            href="/links"
                            className="inline-flex items-center gap-1.5 text-xs font-medium text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white"
                        >
                            <ArrowLeft className="size-3.5" />
                            <span>Back to My Links</span>
                        </Link>

                        <div className="flex flex-wrap items-center gap-2.5">
                            <a
                                href={link.short_url}
                                target="_blank"
                                rel="noreferrer"
                                className="inline-flex items-center gap-1.5 text-xl font-bold text-indigo-600 hover:underline dark:text-indigo-400"
                            >
                                <span>{link.short_url}</span>
                                <ExternalLink className="size-4" />
                            </a>
                            <StatusBadge
                                isActive={link.is_active}
                                isExpired={link.is_expired}
                                isClickLimitReached={link.is_click_limit_reached}
                                hasPassword={link.has_password}
                            />
                            {link.max_clicks != null && (
                                <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                                    Quota: {link.click_count} / {link.max_clicks} clicks
                                </span>
                            )}
                        </div>

                        {link.title && (
                            <p className="text-sm font-medium text-slate-800 dark:text-slate-200">{link.title}</p>
                        )}
                        {(link.campaign || (link.tags && link.tags.length > 0)) && (
                            <div className="flex flex-wrap items-center gap-1.5">
                                {link.campaign && (
                                    <Link
                                        href={`/links?campaign=${link.campaign.slug}`}
                                        className={`rounded-md px-2.5 py-0.5 text-xs font-semibold ${badgeClassForColor(link.campaign.color)}`}
                                    >
                                        {link.campaign.name}
                                    </Link>
                                )}
                                {link.tags?.map((item) => (
                                    <Link
                                        key={item.id}
                                        href={`/links?tag=${item.slug}`}
                                        className={`rounded-full px-2.5 py-0.5 text-[11px] font-medium ${badgeClassForColor(item.color)}`}
                                    >
                                        #{item.name}
                                    </Link>
                                ))}
                            </div>
                        )}
                        <p className="max-w-2xl truncate text-xs text-slate-500 dark:text-slate-400">
                            {link.original_url}
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                        <CopyButton value={link.short_url} />

                        <button
                            type="button"
                            onClick={handleFetchTitle}
                            disabled={fetchingTitle}
                            className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-60 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                        >
                            <RefreshCw className={`size-4 ${fetchingTitle ? 'animate-spin' : ''}`} />
                            <span>{fetchingTitle ? 'Fetching...' : 'Fetch Title'}</span>
                        </button>

                        <button
                            type="button"
                            onClick={() => setQrOpen(true)}
                            className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                        >
                            <QrCode className="size-4" />
                            <span>QR Code</span>
                        </button>

                        <button
                            type="button"
                            onClick={handleToggleStatus}
                            className={`rounded-xl border px-3.5 py-2 text-xs font-semibold transition ${
                                link.is_active
                                    ? 'border-amber-200 bg-amber-50 text-amber-800 hover:bg-amber-100 dark:border-amber-800/70 dark:bg-amber-950/60 dark:text-amber-300'
                                    : 'border-emerald-200 bg-emerald-50 text-emerald-800 hover:bg-emerald-100 dark:border-emerald-800/70 dark:bg-emerald-950/60 dark:text-emerald-300'
                            }`}
                        >
                            {link.is_active ? 'Disable' : 'Enable'}
                        </button>

                        <a
                            href={exportHref}
                            className="inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 px-3.5 py-2 text-xs font-semibold text-white transition hover:bg-indigo-700"
                        >
                            <Download className="size-4" />
                            <span>Export CSV</span>
                        </a>
                    </div>
                </div>

                <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
                    <div className="flex flex-wrap items-center gap-2">
                        <div className="inline-flex flex-wrap rounded-xl border border-slate-200 bg-slate-50 p-1 text-xs font-medium dark:border-slate-700 dark:bg-slate-950">
                            {rangeOptions.map((opt) => (
                                <button
                                    key={opt.value}
                                    type="button"
                                    onClick={() => applyFilter(opt.value, fromDate, toDate, filters.exclude_bots)}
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

                        <form onSubmit={handleCustomSubmit} className="flex flex-wrap items-center gap-2 text-xs">
                            <input
                                type="date"
                                aria-label="From date"
                                value={fromDate}
                                onChange={(e) => setFromDate(e.target.value)}
                                className="rounded-xl border border-slate-300 bg-white px-2.5 py-1.5 text-slate-800 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            <span className="text-slate-400">to</span>
                            <input
                                type="date"
                                aria-label="To date"
                                value={toDate}
                                onChange={(e) => setToDate(e.target.value)}
                                className="rounded-xl border border-slate-300 bg-white px-2.5 py-1.5 text-slate-800 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            <button
                                type="submit"
                                className="rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 font-semibold text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                            >
                                Apply Range
                            </button>
                        </form>
                    </div>

                    <label className="inline-flex cursor-pointer items-center gap-2 text-xs font-medium text-slate-700 dark:text-slate-200">
                        <input
                            type="checkbox"
                            checked={filters.exclude_bots}
                            onChange={(e) => applyFilter(filters.range, fromDate, toDate, e.target.checked)}
                            className="size-4 rounded border-slate-300 text-indigo-600 dark:border-slate-700"
                        />
                        <span>Hide Bot Traffic</span>
                    </label>
                </div>

                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center justify-between text-slate-500 dark:text-slate-400">
                            <span className="text-xs font-medium uppercase">Period Clicks</span>
                            <MousePointerClick className="size-4 text-indigo-600 dark:text-indigo-400" />
                        </div>
                        <p className="mt-2 text-2xl font-bold text-slate-900 dark:text-white">{summary.total_clicks}</p>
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
                            <span className="text-xs font-medium uppercase">Bot Clicks</span>
                            <ShieldAlert className="size-4 text-amber-600 dark:text-amber-400" />
                        </div>
                        <p className="mt-2 text-2xl font-bold text-slate-900 dark:text-white">{summary.bot_clicks}</p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center justify-between text-slate-500 dark:text-slate-400">
                            <span className="text-xs font-medium uppercase">All-Time Clicks</span>
                            <Globe className="size-4 text-sky-600 dark:text-sky-400" />
                        </div>
                        <p className="mt-2 text-2xl font-bold text-slate-900 dark:text-white">{link.click_count}</p>
                    </div>
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                    <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                        Click Performance Over Time
                    </h2>
                    <ClickTimelineChart points={timeline} />
                </div>

                <LinkTargetsPanel linkId={link.id} defaultUrl={link.original_url} targets={targets} />

                <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                    <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                        Routing &amp; A/B Variant Performance
                    </h2>
                    <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                        Clicks and unique visitors broken down by matched rule, A/B variant, or default fallback.
                    </p>
                    {targetStats.length === 0 ? (
                        <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">
                            No routing performance data recorded in this period.
                        </p>
                    ) : (
                        <div className="mt-4 space-y-3">
                            {targetStats.map((item) => (
                                <div key={item.target_label} className="space-y-1.5">
                                    <div className="flex items-center justify-between gap-2 text-xs">
                                        <span className="font-semibold text-slate-800 dark:text-slate-200">
                                            {item.target_label}
                                        </span>
                                        <span className="shrink-0 text-slate-600 dark:text-slate-400">
                                            <strong className="text-slate-900 dark:text-white">{item.clicks}</strong>{' '}
                                            clicks · {item.unique_visitors} unique ({item.percentage}%)
                                        </span>
                                    </div>
                                    <div className="h-2 overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                                        <div
                                            className="h-full rounded-full bg-violet-600 dark:bg-violet-500"
                                            style={{ width: `${Math.max(4, item.percentage)}%` }}
                                        />
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </div>

                <div className="grid gap-6 lg:grid-cols-2">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center gap-2">
                            <Globe className="size-4 text-indigo-600 dark:text-indigo-400" />
                            <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                                Clicks by Country
                            </h2>
                        </div>
                        <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                            Country distribution resolved from proxy headers or visitor IP geolocation.
                        </p>

                        {countries.length === 0 ? (
                            <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">
                                No country data recorded in this period.
                            </p>
                        ) : (
                            <div className="mt-4 space-y-3">
                                {countries.map((item) => (
                                    <div key={item.country_code} className="space-y-1.5">
                                        <div className="flex items-center justify-between gap-2 text-xs">
                                            <CountryBadge code={item.country_code} name={item.country_name} />
                                            <span className="shrink-0 text-slate-600 dark:text-slate-400">
                                                <strong className="text-slate-900 dark:text-white">
                                                    {item.clicks}
                                                </strong>{' '}
                                                clicks · {item.unique_visitors} unique ({item.percentage}%)
                                            </span>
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

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center gap-2">
                            <MapPin className="size-4 text-emerald-600 dark:text-emerald-400" />
                            <h2 className="text-base font-semibold text-slate-900 dark:text-white">Top Cities</h2>
                        </div>
                        <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                            Cities detected from visitor IP lookup or edge geo headers.
                        </p>

                        {cities.length === 0 ? (
                            <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">
                                No city-level geolocation recorded yet (localhost traffic has no city).
                            </p>
                        ) : (
                            <div className="mt-4 space-y-3">
                                {cities.map((item) => {
                                    const pct = Math.round((item.clicks / maxCityClicks) * 100);
                                    return (
                                        <div key={`${item.city}-${item.country_code}`} className="space-y-1.5">
                                            <div className="flex items-center justify-between gap-2 text-xs">
                                                <div className="flex min-w-0 items-center gap-2">
                                                    <span className="truncate font-medium text-slate-800 dark:text-slate-200">
                                                        {item.city}
                                                    </span>
                                                    <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-500 uppercase dark:bg-slate-800 dark:text-slate-400">
                                                        {item.country_code}
                                                    </span>
                                                </div>
                                                <span className="shrink-0 font-semibold text-slate-600 dark:text-slate-400">
                                                    {item.clicks} clicks
                                                </span>
                                            </div>
                                            <div className="h-2 overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                                                <div
                                                    className="h-full rounded-full bg-emerald-600 dark:bg-emerald-500"
                                                    style={{ width: `${Math.max(4, pct)}%` }}
                                                />
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        )}
                    </div>
                </div>

                <div className="grid gap-6 lg:grid-cols-3">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center gap-2">
                            <Laptop className="size-4 text-indigo-600 dark:text-indigo-400" />
                            <h2 className="text-base font-semibold text-slate-900 dark:text-white">Devices</h2>
                        </div>
                        <BreakdownBars
                            items={devices.map((d) => ({ label: d.device_type, clicks: d.clicks }))}
                            emptyMessage="No device data recorded."
                        />
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">Top Browsers</h2>
                        <BreakdownBars
                            items={browsers.map((b) => ({ label: b.name, clicks: b.clicks }))}
                            emptyMessage="No browser data recorded."
                            barClass="bg-sky-600 dark:bg-sky-500"
                        />
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">Operating Systems</h2>
                        <BreakdownBars
                            items={operating_systems.map((o) => ({ label: o.name, clicks: o.clicks }))}
                            emptyMessage="No OS data recorded."
                            barClass="bg-emerald-600 dark:bg-emerald-500"
                        />
                    </div>
                </div>

                <div className="grid gap-6 lg:grid-cols-3">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">Traffic Sources</h2>
                        <BreakdownBars
                            items={traffic_sources.map((s) => ({ label: s.source, clicks: s.clicks }))}
                            emptyMessage="No traffic source data recorded."
                            barClass="bg-violet-600 dark:bg-violet-500"
                        />
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">Top Referrers</h2>
                        <BreakdownBars
                            items={top_referrers.map((r) => ({ label: r.host, clicks: r.clicks }))}
                            emptyMessage="No external referrers recorded."
                            barClass="bg-amber-600 dark:bg-amber-500"
                        />
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex items-center gap-2">
                            <Tag className="size-4 text-indigo-600 dark:text-indigo-400" />
                            <h2 className="text-base font-semibold text-slate-900 dark:text-white">UTM Campaigns</h2>
                        </div>
                        {utm_campaigns.length === 0 ? (
                            <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">
                                No UTM parameters recorded.
                            </p>
                        ) : (
                            <div className="mt-4 divide-y divide-slate-100 text-xs dark:divide-slate-800">
                                {utm_campaigns.map((u, idx) => (
                                    <div key={idx} className="flex items-center justify-between gap-2 py-2.5">
                                        <div className="min-w-0">
                                            <p className="truncate font-semibold text-slate-800 dark:text-slate-200">
                                                {u.campaign || '—'}
                                            </p>
                                            <p className="truncate text-slate-500 dark:text-slate-400">
                                                {u.source || '—'} / {u.medium || '—'}
                                            </p>
                                        </div>
                                        <span className="shrink-0 rounded-md bg-slate-100 px-2 py-0.5 font-semibold text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                                            {u.clicks}
                                        </span>
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>
                </div>
            </div>

            <QRCodeModal link={qrOpen ? link : null} onClose={() => setQrOpen(false)} />
        </AppLayout>
    );
}
