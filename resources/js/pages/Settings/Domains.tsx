import { Head, router, useForm } from '@inertiajs/react';
import { CheckCircle2, Clock, Globe2, Loader2, Plus, RefreshCw, ShieldAlert, Trash2 } from 'lucide-react';
import { useState } from 'react';
import CopyButton from '../../components/CopyButton';
import AppLayout from '../../layouts/AppLayout';
import type { CustomDomainItem } from '../../types';

interface Props {
    domains: CustomDomainItem[];
    cnameTarget: string;
}

export default function DomainsIndex({ domains, cnameTarget }: Props) {
    const [verifyingId, setVerifyingId] = useState<number | null>(null);
    const [deletingId, setDeletingId] = useState<number | null>(null);

    const { data, setData, post, processing, errors, reset } = useForm({
        domain: '',
    });

    function submit(event: React.FormEvent) {
        event.preventDefault();
        post('/settings/domains', {
            preserveScroll: true,
            onSuccess: () => reset('domain'),
        });
    }

    function handleVerify(domain: CustomDomainItem) {
        setVerifyingId(domain.id);
        router.post(
            `/settings/domains/${domain.id}/verify`,
            {},
            {
                preserveScroll: true,
                onFinish: () => setVerifyingId(null),
            },
        );
    }

    function handleDelete(domain: CustomDomainItem) {
        if (
            !window.confirm(`Remove custom domain ${domain.domain}? Existing links will revert to the default domain.`)
        ) {
            return;
        }
        setDeletingId(domain.id);
        router.delete(`/settings/domains/${domain.id}`, {
            preserveScroll: true,
            onFinish: () => setDeletingId(null),
        });
    }

    return (
        <AppLayout>
            <Head title="Custom Domains" />

            <div className="space-y-6">
                <div>
                    <h1 className="text-2xl font-bold text-slate-900 dark:text-white">Custom Domains</h1>
                    <p className="text-sm text-slate-500 dark:text-slate-400">
                        Connect branded domains (e.g. go.mybrand.com) and verify ownership via DNS CNAME or TXT records.
                    </p>
                </div>

                <form
                    onSubmit={submit}
                    className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900"
                >
                    <h2 className="text-sm font-semibold text-slate-900 dark:text-white">Add Branded Domain</h2>
                    <div className="mt-3 flex flex-col gap-3 sm:flex-row sm:items-start">
                        <div className="grow">
                            <input
                                type="text"
                                required
                                aria-label="Custom domain"
                                placeholder="go.mybrand.com"
                                value={data.domain}
                                onChange={(e) => setData('domain', e.target.value)}
                                className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {errors.domain && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.domain}</p>
                            )}
                        </div>
                        <button
                            type="submit"
                            disabled={processing}
                            className="inline-flex shrink-0 items-center justify-center gap-2 rounded-xl bg-indigo-600 px-5 py-2.5 text-sm font-semibold text-white shadow-xs transition hover:bg-indigo-700 active:scale-[0.98] disabled:opacity-60"
                        >
                            {processing ? <Loader2 className="size-4 animate-spin" /> : <Plus className="size-4" />}
                            <span>{processing ? 'Adding...' : 'Add Domain'}</span>
                        </button>
                    </div>
                </form>

                {domains.length === 0 ? (
                    <div className="rounded-2xl border border-slate-200 bg-white p-10 text-center dark:border-slate-800 dark:bg-slate-900">
                        <Globe2 className="mx-auto size-8 text-slate-400" />
                        <p className="mt-2 text-sm font-medium text-slate-700 dark:text-slate-300">
                            No custom domains configured yet.
                        </p>
                        <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                            Add a domain above to unlock branded short links.
                        </p>
                    </div>
                ) : (
                    <div className="space-y-4">
                        {domains.map((item) => {
                            const isVerifying = verifyingId === item.id;
                            const isDeleting = deletingId === item.id;

                            return (
                                <div
                                    key={item.id}
                                    className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs transition hover:border-slate-300 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-slate-700"
                                >
                                    <div className="flex flex-wrap items-center justify-between gap-4">
                                        <div className="space-y-1">
                                            <div className="flex flex-wrap items-center gap-2">
                                                <span className="text-base font-bold text-slate-900 dark:text-white">
                                                    {item.domain}
                                                </span>
                                                {item.status === 'verified' ? (
                                                    <span className="inline-flex items-center gap-1 rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-medium text-emerald-800 dark:bg-emerald-950/70 dark:text-emerald-300">
                                                        <CheckCircle2 className="size-3.5" />
                                                        Verified
                                                    </span>
                                                ) : item.status === 'failed' ? (
                                                    <span className="inline-flex items-center gap-1 rounded-full bg-rose-100 px-2.5 py-0.5 text-xs font-medium text-rose-800 dark:bg-rose-950/70 dark:text-rose-300">
                                                        <ShieldAlert className="size-3.5" />
                                                        Verification Failed
                                                    </span>
                                                ) : (
                                                    <span className="inline-flex items-center gap-1 rounded-full bg-amber-100 px-2.5 py-0.5 text-xs font-medium text-amber-800 dark:bg-amber-950/70 dark:text-amber-300">
                                                        <Clock className="size-3.5" />
                                                        Pending DNS
                                                    </span>
                                                )}
                                            </div>
                                            {item.last_error && (
                                                <p className="text-xs text-rose-600 dark:text-rose-400">
                                                    {item.last_error}
                                                </p>
                                            )}
                                        </div>

                                        <div className="flex flex-wrap items-center gap-2">
                                            <button
                                                type="button"
                                                disabled={isVerifying || isDeleting}
                                                onClick={() => handleVerify(item)}
                                                className="inline-flex items-center gap-1.5 rounded-xl border border-indigo-200 bg-indigo-50 px-3.5 py-2 text-xs font-semibold text-indigo-700 transition hover:bg-indigo-100 active:scale-[0.98] disabled:opacity-60 dark:border-indigo-800/70 dark:bg-indigo-950/60 dark:text-indigo-300"
                                            >
                                                <RefreshCw
                                                    className={`size-3.5 ${isVerifying ? 'animate-spin' : ''}`}
                                                />
                                                <span>{isVerifying ? 'Verifying...' : 'Verify DNS'}</span>
                                            </button>

                                            <button
                                                type="button"
                                                disabled={isDeleting || isVerifying}
                                                onClick={() => handleDelete(item)}
                                                aria-label={`Delete ${item.domain}`}
                                                className="rounded-xl border border-rose-200 bg-white p-2 text-rose-600 transition hover:bg-rose-50 active:scale-95 disabled:opacity-60 dark:border-rose-900/60 dark:bg-slate-800 dark:text-rose-400 dark:hover:bg-rose-950/60"
                                            >
                                                {isDeleting ? (
                                                    <Loader2 className="size-4 animate-spin" />
                                                ) : (
                                                    <Trash2 className="size-4" />
                                                )}
                                            </button>
                                        </div>
                                    </div>

                                    <div className="mt-4 grid gap-3 rounded-xl border border-slate-100 bg-slate-50/70 p-4 text-xs sm:grid-cols-2 dark:border-slate-800 dark:bg-slate-950/60">
                                        <div className="space-y-1">
                                            <p className="font-semibold text-slate-700 dark:text-slate-200">
                                                Option A: CNAME Record
                                            </p>
                                            <p className="text-slate-500 dark:text-slate-400">
                                                Host:{' '}
                                                <code className="font-mono text-slate-800 dark:text-slate-200">
                                                    {item.domain}
                                                </code>
                                            </p>
                                            <div className="flex items-center gap-2">
                                                <code className="truncate rounded bg-white px-2 py-1 font-mono text-[11px] text-slate-700 dark:bg-slate-900 dark:text-slate-300">
                                                    {cnameTarget}
                                                </code>
                                                <CopyButton value={cnameTarget} />
                                            </div>
                                        </div>

                                        <div className="space-y-1">
                                            <p className="font-semibold text-slate-700 dark:text-slate-200">
                                                Option B: TXT Verification Record
                                            </p>
                                            <p className="text-slate-500 dark:text-slate-400">
                                                Host:{' '}
                                                <code className="font-mono text-slate-800 dark:text-slate-200">
                                                    _shortify.{item.domain}
                                                </code>
                                            </p>
                                            <div className="flex items-center gap-2">
                                                <code className="truncate rounded bg-white px-2 py-1 font-mono text-[11px] text-slate-700 dark:bg-slate-900 dark:text-slate-300">
                                                    {item.verification_token}
                                                </code>
                                                <CopyButton value={item.verification_token} />
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            );
                        })}
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
