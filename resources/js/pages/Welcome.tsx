import { Form, Head, Link, usePage } from '@inertiajs/react';
import { ArrowRight, ChevronDown, Clock, Link2, QrCode, Shield, Sparkles } from 'lucide-react';
import { useState } from 'react';
import CopyButton from '../components/CopyButton';
import LinkResultCard from '../components/LinkResultCard';
import QRCodeModal from '../components/QRCodeModal';
import StatusBadge from '../components/StatusBadge';
import GuestLayout from '../layouts/GuestLayout';
import type { LinkItem, SharedProps } from '../types';

interface Props {
    recentLinks: LinkItem[];
}

export default function Welcome({ recentLinks }: Props) {
    const page = usePage<SharedProps>();
    const user = page.props.auth?.user;
    const latestLink = page.flash?.latestLink as LinkItem | undefined;

    const [showAdvanced, setShowAdvanced] = useState(false);
    const [qrLink, setQrLink] = useState<LinkItem | null>(null);

    return (
        <GuestLayout>
            <Head title="Shortify — URL Shortener & QR Code Generator" />
            <section className="relative overflow-hidden bg-gradient-to-b from-indigo-50/70 via-white to-slate-50 pt-14 pb-16 dark:from-indigo-950/30 dark:via-slate-950 dark:to-slate-950">
                <div className="mx-auto max-w-4xl px-4 text-center sm:px-6">
                    <span className="inline-flex items-center gap-2 rounded-full border border-indigo-200 bg-white px-3.5 py-1 text-xs font-semibold text-indigo-700 shadow-2xs dark:border-indigo-800/70 dark:bg-slate-900 dark:text-indigo-300">
                        <Sparkles className="size-3.5" />
                        URL Shortener + Instant QR Code
                    </span>
                    <h1 className="mt-5 text-3xl font-bold tracking-tight text-slate-900 sm:text-5xl dark:text-white">
                        Turn Long URLs Into{' '}
                        <span className="text-indigo-600 dark:text-indigo-400">Short Links &amp; QR Codes</span>
                    </h1>
                    <p className="mx-auto mt-4 max-w-2xl text-base text-slate-600 dark:text-slate-400">
                        Shorten complex links in seconds. Get a clean, memorable short URL along with a ready-to-share
                        SVG/PNG QR code for social media, slides, or print.
                    </p>

                    <div className="mt-8 rounded-2xl border border-slate-200 bg-white p-5 text-left shadow-lg sm:p-6 dark:border-slate-800 dark:bg-slate-900 dark:shadow-black/30">
                        <Form action="/shorten" method="post" resetOnSuccess>
                            {({ errors, processing }) => (
                                <div className="space-y-4">
                                    <div className="flex flex-col gap-3 sm:flex-row">
                                        <div className="grow">
                                            <label htmlFor="original_url" className="sr-only">
                                                Long URL
                                            </label>
                                            <input
                                                id="original_url"
                                                name="original_url"
                                                type="url"
                                                required
                                                placeholder="Paste your long URL here (https://...)"
                                                className="w-full rounded-xl border border-slate-300 bg-white px-4 py-3.5 text-sm text-slate-900 placeholder:text-slate-400 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:placeholder:text-slate-500"
                                            />
                                        </div>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="inline-flex shrink-0 items-center justify-center gap-2 rounded-xl bg-indigo-600 px-6 py-3.5 text-sm font-semibold text-white shadow-xs transition hover:bg-indigo-700 disabled:opacity-60"
                                        >
                                            <span>{processing ? 'Shortening...' : 'Shorten URL'}</span>
                                            <ArrowRight className="size-4" />
                                        </button>
                                    </div>
                                    {errors.original_url && (
                                        <p className="text-xs font-medium text-rose-600 dark:text-rose-400">
                                            {errors.original_url}
                                        </p>
                                    )}

                                    <div>
                                        <button
                                            type="button"
                                            onClick={() => setShowAdvanced((v) => !v)}
                                            className="inline-flex items-center gap-1.5 text-xs font-medium text-slate-600 hover:text-indigo-600 dark:text-slate-400 dark:hover:text-indigo-400"
                                        >
                                            <span>Custom Alias &amp; Expiration Options</span>
                                            <ChevronDown
                                                className={`size-4 transition-transform ${showAdvanced ? 'rotate-180' : ''}`}
                                            />
                                        </button>

                                        {showAdvanced && (
                                            <div className="mt-3 grid gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4 sm:grid-cols-2 dark:border-slate-800 dark:bg-slate-950">
                                                <div>
                                                    <label
                                                        htmlFor="slug"
                                                        className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                                                    >
                                                        Custom Alias (Optional)
                                                    </label>
                                                    <input
                                                        id="slug"
                                                        name="slug"
                                                        type="text"
                                                        placeholder="e.g. summer-sale-2026"
                                                        className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                                                    />
                                                    {errors.slug && (
                                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">
                                                            {errors.slug}
                                                        </p>
                                                    )}
                                                </div>

                                                <div>
                                                    <label
                                                        htmlFor="expires_in_days"
                                                        className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                                                    >
                                                        Expiration
                                                    </label>
                                                    <select
                                                        id="expires_in_days"
                                                        name="expires_in_days"
                                                        defaultValue={user ? '' : '7'}
                                                        className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                                                    >
                                                        {user && <option value="">Permanent (No Expiry)</option>}
                                                        <option value="1">1 Day</option>
                                                        <option value="7">7 Days</option>
                                                        <option value="30">30 Days</option>
                                                    </select>
                                                    {errors.expires_in_days && (
                                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">
                                                            {errors.expires_in_days}
                                                        </p>
                                                    )}
                                                </div>
                                            </div>
                                        )}
                                    </div>
                                </div>
                            )}
                        </Form>
                    </div>

                    {latestLink && (
                        <div className="mt-6 text-left">
                            <LinkResultCard link={latestLink} />
                        </div>
                    )}
                </div>
            </section>

            <section className="mx-auto max-w-5xl px-4 pb-16 sm:px-6">
                {recentLinks.length > 0 && (
                    <div className="mb-12 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs sm:p-6 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-4 dark:border-slate-800">
                            <div>
                                <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                                    {user ? 'Your Recent Links' : 'Recent Session Links'}
                                </h2>
                                <p className="text-xs text-slate-500 dark:text-slate-400">
                                    {user
                                        ? 'Manage all your links from the Dashboard or My Links page.'
                                        : 'Sign up or sign in to keep these links permanently and enable password protection.'}
                                </p>
                            </div>
                            {!user && (
                                <Link
                                    href="/register"
                                    className="rounded-xl bg-indigo-50 px-3.5 py-2 text-xs font-semibold text-indigo-700 transition hover:bg-indigo-100 dark:bg-indigo-950/70 dark:text-indigo-300 dark:hover:bg-indigo-900/70"
                                >
                                    Save to Account
                                </Link>
                            )}
                        </div>

                        <div className="mt-4 divide-y divide-slate-100 dark:divide-slate-800">
                            {recentLinks.map((item) => (
                                <div
                                    key={item.id}
                                    className="flex flex-col justify-between gap-3 py-3.5 sm:flex-row sm:items-center"
                                >
                                    <div className="min-w-0 space-y-1">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <a
                                                href={item.short_url}
                                                target="_blank"
                                                rel="noreferrer"
                                                className="font-semibold text-indigo-600 hover:underline dark:text-indigo-400"
                                            >
                                                {item.short_url}
                                            </a>
                                            <StatusBadge
                                                isActive={item.is_active}
                                                isExpired={item.is_expired}
                                                isClickLimitReached={item.is_click_limit_reached}
                                                hasPassword={item.has_password}
                                            />
                                        </div>
                                        <p className="truncate text-xs text-slate-500 dark:text-slate-400">
                                            {item.original_url}
                                        </p>
                                    </div>

                                    <div className="flex shrink-0 items-center gap-2">
                                        <span className="rounded-lg bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                                            {item.click_count} clicks
                                        </span>
                                        <CopyButton value={item.short_url} />
                                        <button
                                            type="button"
                                            onClick={() => setQrLink(item)}
                                            className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                                        >
                                            <QrCode className="size-3.5" />
                                            <span>QR</span>
                                        </button>
                                    </div>
                                </div>
                            ))}
                        </div>
                    </div>
                )}

                <div className="grid gap-5 md:grid-cols-3">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex size-10 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600 dark:bg-indigo-950/70 dark:text-indigo-400">
                            <Link2 className="size-5" />
                        </div>
                        <h3 className="mt-4 text-base font-semibold text-slate-900 dark:text-white">
                            Clean Custom Aliases
                        </h3>
                        <p className="mt-1.5 text-sm text-slate-600 dark:text-slate-400">
                            Choose memorable custom slugs for marketing campaigns, bios, or shared documents.
                        </p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex size-10 items-center justify-center rounded-xl bg-emerald-50 text-emerald-600 dark:bg-emerald-950/70 dark:text-emerald-400">
                            <QrCode className="size-5" />
                        </div>
                        <h3 className="mt-4 text-base font-semibold text-slate-900 dark:text-white">
                            SVG &amp; PNG QR Codes
                        </h3>
                        <p className="mt-1.5 text-sm text-slate-600 dark:text-slate-400">
                            Every shortened link automatically gets a high-resolution QR code ready to download anytime.
                        </p>
                    </div>

                    <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex size-10 items-center justify-center rounded-xl bg-amber-50 text-amber-600 dark:bg-amber-950/70 dark:text-amber-400">
                            <Clock className="size-5" />
                        </div>
                        <h3 className="mt-4 text-base font-semibold text-slate-900 dark:text-white">
                            Expiry &amp; Access Control
                        </h3>
                        <p className="mt-1.5 text-sm text-slate-600 dark:text-slate-400">
                            Schedule automatic link expiration, toggle availability instantly, or lock with a password.
                        </p>
                    </div>
                </div>

                {!user && (
                    <div className="mt-8 flex flex-col items-center justify-between gap-4 rounded-2xl border border-slate-200 bg-slate-900 p-6 text-white sm:flex-row dark:border-slate-800">
                        <div className="flex items-start gap-3">
                            <Shield className="mt-0.5 size-6 shrink-0 text-indigo-400" />
                            <div>
                                <h3 className="text-base font-semibold">Need Full Control Over Your Links?</h3>
                                <p className="mt-1 text-sm text-slate-300">
                                    Create a free account to manage all your links, enable password protection, track
                                    visitors by country, and keep links permanently.
                                </p>
                            </div>
                        </div>
                        <Link
                            href="/register"
                            className="shrink-0 rounded-xl bg-indigo-500 px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-indigo-400"
                        >
                            Create Free Account
                        </Link>
                    </div>
                )}
            </section>

            <QRCodeModal link={qrLink} onClose={() => setQrLink(null)} />
        </GuestLayout>
    );
}
