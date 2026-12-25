import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    BarChart3,
    ExternalLink,
    FolderKanban,
    Loader2,
    Pencil,
    Plus,
    QrCode,
    Search,
    Trash2,
    Upload,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import CopyButton from '../../components/CopyButton';
import LinkFormModal from '../../components/LinkFormModal';
import LinkResultCard from '../../components/LinkResultCard';
import Pagination from '../../components/Pagination';
import QRCodeModal from '../../components/QRCodeModal';
import StatusBadge from '../../components/StatusBadge';
import AppLayout from '../../layouts/AppLayout';
import type { CampaignItem, CustomDomainItem, LinkItem, Paginated, SharedProps, TagItem } from '../../types';
import { badgeClassForColor } from '../Campaigns/Index';

interface Filters {
    q: string;
    status: string;
    campaign: string;
    tag: string;
}

interface Props {
    links: Paginated<LinkItem>;
    filters: Filters;
    campaigns: CampaignItem[];
    tags: TagItem[];
    domains: CustomDomainItem[];
}

export default function LinksIndex({ links, filters, campaigns, tags, domains }: Props) {
    const page = usePage<SharedProps>();
    const latestLink = page.flash?.latestLink as LinkItem | undefined;

    const [search, setSearch] = useState(filters.q || '');
    const [status, setStatus] = useState(filters.status || 'all');
    const [campaign, setCampaign] = useState(filters.campaign || '');
    const [tag, setTag] = useState(filters.tag || '');
    const [searching, setSearching] = useState(false);
    const [busyAction, setBusyAction] = useState<{ id: number; type: 'toggle' | 'delete' } | null>(null);
    const [formOpen, setFormOpen] = useState(false);
    const [editingLink, setEditingLink] = useState<LinkItem | null>(null);
    const [qrLink, setQrLink] = useState<LinkItem | null>(null);

    useEffect(() => {
        setSearch(filters.q || '');
        setStatus(filters.status || 'all');
        setCampaign(filters.campaign || '');
        setTag(filters.tag || '');
    }, [filters.q, filters.status, filters.campaign, filters.tag]);

    function applyFilters(nextSearch: string, nextStatus: string, nextCampaign: string, nextTag: string) {
        setSearching(true);
        router.get(
            '/links',
            {
                q: nextSearch || undefined,
                status: nextStatus !== 'all' ? nextStatus : undefined,
                campaign: nextCampaign || undefined,
                tag: nextTag || undefined,
            },
            {
                preserveState: true,
                replace: true,
                onFinish: () => setSearching(false),
            },
        );
    }

    function handleSearchSubmit(event: React.FormEvent) {
        event.preventDefault();
        applyFilters(search, status, campaign, tag);
    }

    function handleToggleStatus(link: LinkItem) {
        setBusyAction({ id: link.id, type: 'toggle' });
        router.patch(
            `/links/${link.id}/status`,
            { is_active: !link.is_active },
            {
                preserveScroll: true,
                onFinish: () => setBusyAction(null),
            },
        );
    }

    function handleDelete(link: LinkItem) {
        if (!window.confirm(`Delete link /${link.slug}? This action cannot be undone.`)) {
            return;
        }
        setBusyAction({ id: link.id, type: 'delete' });
        router.delete(`/links/${link.id}`, {
            preserveScroll: true,
            onFinish: () => setBusyAction(null),
        });
    }

    return (
        <AppLayout>
            <Head title="My Links" />

            <div className="space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">My Links</h1>
                        <p className="text-sm text-slate-500 dark:text-slate-400">
                            Manage custom aliases, expiration dates, password protection, status, and QR codes.
                        </p>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        <Link
                            href="/links/bulk"
                            className="inline-flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm font-medium text-slate-700 transition hover:bg-slate-50 active:scale-[0.98] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                        >
                            <Upload className="size-4" />
                            <span>Bulk Import</span>
                        </Link>
                        <button
                            type="button"
                            onClick={() => {
                                setEditingLink(null);
                                setFormOpen(true);
                            }}
                            className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-semibold text-white shadow-xs transition hover:bg-indigo-700 active:scale-[0.98]"
                        >
                            <Plus className="size-4" />
                            <span>Create New Link</span>
                        </button>
                    </div>
                </div>

                {latestLink && <LinkResultCard key={latestLink.id} link={latestLink} autoScroll />}

                <div className="rounded-2xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900">
                    <div className="flex flex-col gap-3 border-b border-slate-200 p-4 sm:flex-row sm:items-center sm:justify-between dark:border-slate-800">
                        <form onSubmit={handleSearchSubmit} className="flex grow items-center gap-2">
                            <div className="relative grow max-w-md">
                                <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-slate-400" />
                                <input
                                    type="text"
                                    aria-label="Search links"
                                    value={search}
                                    onChange={(e) => setSearch(e.target.value)}
                                    placeholder="Search alias, title, or destination URL..."
                                    className="w-full rounded-xl border border-slate-300 bg-white py-2 pr-3 pl-9 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                />
                            </div>
                            <button
                                type="submit"
                                disabled={searching}
                                className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm font-medium text-slate-700 transition hover:bg-slate-100 active:scale-[0.98] disabled:opacity-60 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                            >
                                {searching && <Loader2 className="size-3.5 animate-spin" />}
                                <span>Search</span>
                            </button>
                        </form>

                        <div className="flex flex-wrap items-center gap-2">
                            <select
                                aria-label="Filter campaign"
                                value={campaign}
                                onChange={(e) => {
                                    const next = e.target.value;
                                    setCampaign(next);
                                    applyFilters(search, status, next, tag);
                                }}
                                className="rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm text-slate-700 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            >
                                <option value="">All Campaigns</option>
                                {campaigns.map((camp) => (
                                    <option key={camp.id} value={camp.slug}>
                                        {camp.name}
                                    </option>
                                ))}
                            </select>

                            <select
                                aria-label="Filter tag"
                                value={tag}
                                onChange={(e) => {
                                    const next = e.target.value;
                                    setTag(next);
                                    applyFilters(search, status, campaign, next);
                                }}
                                className="rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm text-slate-700 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            >
                                <option value="">All Tags</option>
                                {tags.map((item) => (
                                    <option key={item.id} value={item.slug}>
                                        #{item.name}
                                    </option>
                                ))}
                            </select>

                            <select
                                aria-label="Filter status"
                                value={status}
                                onChange={(e) => {
                                    const next = e.target.value;
                                    setStatus(next);
                                    applyFilters(search, next, campaign, tag);
                                }}
                                className="rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm text-slate-700 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            >
                                <option value="all">All Statuses</option>
                                <option value="active">Active</option>
                                <option value="inactive">Inactive</option>
                                <option value="expired">Expired</option>
                                <option value="limit_reached">Click Limit Reached</option>
                                <option value="protected">Password Protected</option>
                            </select>
                        </div>
                    </div>

                    {links.data.length === 0 ? (
                        <div className="px-6 py-12 text-center">
                            <p className="text-sm font-medium text-slate-700 dark:text-slate-300">
                                No matching links found.
                            </p>
                            <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                                Click &quot;Create New Link&quot; to shorten a URL and generate its QR code.
                            </p>
                        </div>
                    ) : (
                        <div className="divide-y divide-slate-100 dark:divide-slate-800">
                            {links.data.map((link) => {
                                const isToggling = busyAction?.id === link.id && busyAction.type === 'toggle';
                                const isDeleting = busyAction?.id === link.id && busyAction.type === 'delete';

                                return (
                                    <div
                                        key={link.id}
                                        className="flex flex-col justify-between gap-4 p-4 transition hover:bg-slate-50/70 lg:flex-row lg:items-center dark:hover:bg-slate-800/40"
                                    >
                                        <div className="min-w-0 space-y-1.5">
                                            <div className="flex flex-wrap items-center gap-2">
                                                <a
                                                    href={link.short_url}
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="inline-flex items-center gap-1 font-semibold text-indigo-600 hover:underline dark:text-indigo-400"
                                                >
                                                    <span>{link.short_url}</span>
                                                    <ExternalLink className="size-3.5" />
                                                </a>
                                                <StatusBadge
                                                    isActive={link.is_active}
                                                    isExpired={link.is_expired}
                                                    isClickLimitReached={link.is_click_limit_reached}
                                                    hasPassword={link.has_password}
                                                />
                                                {link.title && (
                                                    <span className="rounded-md bg-slate-100 px-2 py-0.5 text-xs text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                                                        {link.title}
                                                    </span>
                                                )}
                                                {link.campaign && (
                                                    <button
                                                        type="button"
                                                        onClick={() => {
                                                            const next = link.campaign!.slug;
                                                            setCampaign(next);
                                                            applyFilters(search, status, next, tag);
                                                        }}
                                                        className={`inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-xs font-medium ${badgeClassForColor(link.campaign.color)}`}
                                                    >
                                                        <FolderKanban className="size-3" />
                                                        <span>{link.campaign.name}</span>
                                                    </button>
                                                )}
                                                {link.tags &&
                                                    link.tags.map((item) => (
                                                        <button
                                                            key={item.id}
                                                            type="button"
                                                            onClick={() => {
                                                                setTag(item.slug);
                                                                applyFilters(search, status, campaign, item.slug);
                                                            }}
                                                            className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${badgeClassForColor(item.color)}`}
                                                        >
                                                            #{item.name}
                                                        </button>
                                                    ))}
                                            </div>

                                            <p className="truncate text-xs text-slate-500 dark:text-slate-400">
                                                {link.original_url}
                                            </p>

                                            <div className="flex flex-wrap items-center gap-3 text-xs text-slate-500 dark:text-slate-400">
                                                <span>
                                                    {link.max_clicks
                                                        ? `${link.click_count} / ${link.max_clicks} clicks`
                                                        : `${link.click_count} clicks`}
                                                </span>
                                                {link.expires_at ? (
                                                    <span>
                                                        Expires {new Date(link.expires_at).toLocaleString('en-US')}
                                                    </span>
                                                ) : (
                                                    <span>Permanent</span>
                                                )}
                                            </div>
                                        </div>

                                        <div className="flex flex-wrap items-center gap-2">
                                            <CopyButton value={link.short_url} />

                                            <Link
                                                href={`/links/${link.id}`}
                                                className="inline-flex items-center gap-1.5 rounded-lg border border-indigo-200 bg-indigo-50 px-3 py-1.5 text-xs font-medium text-indigo-700 transition hover:bg-indigo-100 active:scale-[0.98] dark:border-indigo-800/70 dark:bg-indigo-950/60 dark:text-indigo-300 dark:hover:bg-indigo-900/60"
                                            >
                                                <BarChart3 className="size-3.5" />
                                                <span>Analytics</span>
                                            </Link>

                                            <button
                                                type="button"
                                                onClick={() => setQrLink(link)}
                                                className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-50 active:scale-[0.98] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                                            >
                                                <QrCode className="size-3.5" />
                                                <span>QR Code</span>
                                            </button>

                                            <button
                                                type="button"
                                                disabled={isToggling || isDeleting}
                                                onClick={() => handleToggleStatus(link)}
                                                className={`inline-flex items-center gap-1.5 rounded-lg border px-3 py-1.5 text-xs font-medium transition active:scale-[0.98] disabled:opacity-60 ${
                                                    link.is_active
                                                        ? 'border-amber-200 bg-amber-50 text-amber-800 hover:bg-amber-100 dark:border-amber-800/70 dark:bg-amber-950/60 dark:text-amber-300 dark:hover:bg-amber-900/60'
                                                        : 'border-emerald-200 bg-emerald-50 text-emerald-800 hover:bg-emerald-100 dark:border-emerald-800/70 dark:bg-emerald-950/60 dark:text-emerald-300 dark:hover:bg-emerald-900/60'
                                                }`}
                                            >
                                                {isToggling && <Loader2 className="size-3 animate-spin" />}
                                                <span>{link.is_active ? 'Disable' : 'Enable'}</span>
                                            </button>

                                            <button
                                                type="button"
                                                disabled={isDeleting}
                                                onClick={() => {
                                                    setEditingLink(link);
                                                    setFormOpen(true);
                                                }}
                                                aria-label={`Edit ${link.slug}`}
                                                className="rounded-lg border border-slate-200 bg-white p-1.5 text-slate-600 transition hover:bg-slate-100 active:scale-95 disabled:opacity-60 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700"
                                            >
                                                <Pencil className="size-4" />
                                            </button>

                                            <button
                                                type="button"
                                                disabled={isDeleting || isToggling}
                                                onClick={() => handleDelete(link)}
                                                aria-label={`Delete ${link.slug}`}
                                                className="rounded-lg border border-rose-200 bg-white p-1.5 text-rose-600 transition hover:bg-rose-50 active:scale-95 disabled:opacity-60 dark:border-rose-900/60 dark:bg-slate-800 dark:text-rose-400 dark:hover:bg-rose-950/60"
                                            >
                                                {isDeleting ? (
                                                    <Loader2 className="size-4 animate-spin" />
                                                ) : (
                                                    <Trash2 className="size-4" />
                                                )}
                                            </button>
                                        </div>
                                    </div>
                                );
                            })}
                        </div>
                    )}

                    <Pagination
                        currentPage={links.current_page}
                        lastPage={links.last_page}
                        prevPageUrl={links.prev_page_url}
                        nextPageUrl={links.next_page_url}
                        total={links.total}
                    />
                </div>
            </div>

            <LinkFormModal
                open={formOpen}
                editingLink={editingLink}
                campaigns={campaigns}
                tags={tags}
                domains={domains}
                onClose={() => {
                    setFormOpen(false);
                    setEditingLink(null);
                }}
            />

            <QRCodeModal link={qrLink} onClose={() => setQrLink(null)} />
        </AppLayout>
    );
}
