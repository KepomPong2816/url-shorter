import { Head, router, useForm } from '@inertiajs/react';
import { CheckCircle2, Clock, Globe2, Plus, RefreshCw, ShieldAlert, Trash2 } from 'lucide-react';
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
        router.post(
            `/settings/domains/${domain.id}/verify`,
            {},
            {
                preserveScroll: true,
                onStart: () => setVerifyingId(domain.id),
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
        router.delete(`/settings/domains/${domain.id}`, {
            preserveScroll: true,
            onStart: () => setDeletingId(domain.id),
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
                        Connect branded domains (e.g. go.mybrand.com), verify ownership via TXT record, and point your
                        domain CNAME to route traffic.
                    </p>
                </div>

                <form
                    onSubmit={submit}
                    className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900"
                >
                    <label
                        htmlFor="custom-domain-input"
                        className="text-sm font-semibold text-slate-900 dark:text-white"
                    >
                        Add Branded Domain
                    </label>
                    <div className="mt-3 flex flex-col gap-3 sm:flex-row sm:items-start">
                        <div className="grow">
                            <input
                                id="custom-domain-input"
                                type="text"
                                required
                                placeholder="go.mybrand.com"
                                value={data.domain}
                                onChange={(e) => setData('domain', e.target.value)}
                                className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {errors.domain && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.domain}</p>
                            )}
                        </div>
                        <button
                            type="submit"
                            disabled={processing}
                            className="inline-flex shrink-0 items-center justify-center gap-2 rounded-xl bg-indigo-600 px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-indigo-700 disabled:opacity-60"
                        >
                            <Plus className="size-4" />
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
                        {domains.map((item) => (
                            <div
                                key={item.id}
                                className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900"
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
                                            disabled={verifyingId === item.id}
                                            onClick={() => handleVerify(item)}
                                            className="inline-flex items-center gap-1.5 rounded-xl border border-indigo-200 bg-indigo-50 px-3.5 py-2 text-xs font-semibold text-indigo-700 hover:bg-indigo-100 disabled:opacity-60 dark:border-indigo-800/70 dark:bg-indigo-950/60 dark:text-indigo-300"
                                        >
                                            <RefreshCw
                                                className={`size-3.5 ${verifyingId === item.id ? 'animate-spin' : ''}`}
                                            />
                                            <span>{verifyingId === item.id ? 'Verifying...' : 'Verify DNS'}</span>
                                        </button>

                                        <button
                                            type="button"
                                            disabled={deletingId === item.id}
                                            onClick={() => handleDelete(item)}
                                            aria-label={`Delete ${item.domain}`}
                                            className="rounded-xl border border-rose-200 bg-white p-2 text-rose-600 hover:bg-rose-50 disabled:opacity-60 dark:border-rose-900/60 dark:bg-slate-800 dark:text-rose-400 dark:hover:bg-rose-950/60"
                                        >
                                            <Trash2 className="size-4" />
                                        </button>
                                    </div>
                                </div>

                                <div className="mt-4 grid gap-3 rounded-xl border border-slate-100 bg-slate-50/70 p-4 text-xs sm:grid-cols-2 dark:border-slate-800 dark:bg-slate-950/60">
                                    <div className="space-y-1">
                                        <p className="font-semibold text-slate-700 dark:text-slate-200">
                                            Step 1 (Required): TXT Ownership Record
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

                                    <div className="space-y-1">
                                        <p className="font-semibold text-slate-700 dark:text-slate-200">
                                            Step 2 (Traffic Routing): CNAME Record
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
                                </div>
                            </div>
                        ))}
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
