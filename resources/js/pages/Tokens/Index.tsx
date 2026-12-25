import { Form, Head, router, usePage } from '@inertiajs/react';
import { AlertTriangle, KeyRound, Loader2, Plus, Terminal, Trash2 } from 'lucide-react';
import { useState } from 'react';
import CopyButton from '../../components/CopyButton';
import AppLayout from '../../layouts/AppLayout';
import type { APITokenItem, SharedProps } from '../../types';

interface Props {
    tokens: APITokenItem[];
}

export default function TokensIndex({ tokens }: Props) {
    const page = usePage<SharedProps>();
    const plainTextToken = typeof page.flash?.plainTextToken === 'string' ? page.flash.plainTextToken : null;
    const baseUrl = page.props.appUrl || 'http://localhost:8000';
    const [revokingId, setRevokingId] = useState<number | null>(null);

    function handleRevoke(token: APITokenItem) {
        if (!window.confirm(`Revoke API token "${token.name}"? Requests using this token will fail immediately.`)) {
            return;
        }
        setRevokingId(token.id);
        router.delete(`/settings/tokens/${token.id}`, {
            preserveScroll: true,
            onFinish: () => setRevokingId(null),
        });
    }

    return (
        <AppLayout>
            <Head title="API Tokens" />

            <div className="space-y-6">
                <div>
                    <h1 className="text-2xl font-bold text-slate-900 dark:text-white">API Tokens</h1>
                    <p className="text-sm text-slate-500 dark:text-slate-400">
                        Create Bearer tokens to shorten links, inspect analytics, and download QR codes via REST API v1.
                    </p>
                </div>

                {plainTextToken && (
                    <div className="animate-slide-up rounded-2xl border border-amber-300 bg-amber-50 p-5 dark:border-amber-700/70 dark:bg-amber-950/40">
                        <div className="flex items-start gap-3">
                            <AlertTriangle className="mt-0.5 size-5 shrink-0 text-amber-600 dark:text-amber-400" />
                            <div className="min-w-0 grow space-y-3">
                                <div>
                                    <h2 className="text-sm font-semibold text-amber-900 dark:text-amber-200">
                                        Save your new API token now
                                    </h2>
                                    <p className="text-xs text-amber-800 dark:text-amber-300">
                                        For your security, this full token will never be displayed again after you leave
                                        this page.
                                    </p>
                                </div>

                                <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-amber-200 bg-white px-3.5 py-2.5 dark:border-amber-800 dark:bg-slate-950">
                                    <code className="break-all font-mono text-xs text-slate-900 dark:text-slate-100">
                                        {plainTextToken}
                                    </code>
                                    <CopyButton value={plainTextToken} label="Copy Token" />
                                </div>
                            </div>
                        </div>
                    </div>
                )}

                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900">
                    <h2 className="text-base font-semibold text-slate-900 dark:text-white">Create New Token</h2>

                    <Form action="/settings/tokens" method="post" resetOnSuccess className="mt-4">
                        {({ errors, processing }) => (
                            <div className="grid gap-3 md:grid-cols-[1fr_200px_auto]">
                                <div>
                                    <input
                                        name="name"
                                        type="text"
                                        required
                                        aria-label="Token name"
                                        placeholder="Token name (e.g. CLI Production)"
                                        className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                    />
                                    {errors.name && (
                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.name}</p>
                                    )}
                                </div>

                                <div>
                                    <input
                                        name="expires_in_days"
                                        type="number"
                                        min={1}
                                        max={365}
                                        aria-label="Expiry days"
                                        placeholder="Expiry days (optional)"
                                        className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                    />
                                    {errors.expires_in_days && (
                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">
                                            {errors.expires_in_days}
                                        </p>
                                    )}
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="inline-flex items-center justify-center gap-2 rounded-xl bg-indigo-600 px-5 py-2.5 text-sm font-semibold text-white shadow-xs transition hover:bg-indigo-700 active:scale-[0.98] disabled:opacity-60"
                                >
                                    {processing ? (
                                        <Loader2 className="size-4 animate-spin" />
                                    ) : (
                                        <Plus className="size-4" />
                                    )}
                                    <span>{processing ? 'Creating...' : 'Create Token'}</span>
                                </button>
                            </div>
                        )}
                    </Form>
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900">
                    <div className="border-b border-slate-200 px-5 py-4 dark:border-slate-800">
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">Active Tokens</h2>
                    </div>

                    {tokens.length === 0 ? (
                        <div className="px-6 py-10 text-center">
                            <KeyRound className="mx-auto size-8 text-slate-300 dark:text-slate-600" />
                            <p className="mt-2 text-sm font-medium text-slate-700 dark:text-slate-300">
                                No API tokens yet.
                            </p>
                            <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                                Create a token above to authenticate REST API requests.
                            </p>
                        </div>
                    ) : (
                        <div className="divide-y divide-slate-100 dark:divide-slate-800">
                            {tokens.map((token) => {
                                const isRevoking = revokingId === token.id;

                                return (
                                    <div
                                        key={token.id}
                                        className="flex flex-wrap items-center justify-between gap-4 px-5 py-4"
                                    >
                                        <div className="min-w-0 space-y-1">
                                            <div className="flex items-center gap-2">
                                                <span className="font-semibold text-slate-900 dark:text-white">
                                                    {token.name}
                                                </span>
                                                <code className="rounded-md bg-slate-100 px-2 py-0.5 font-mono text-xs text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                                                    {token.token_prefix}...
                                                </code>
                                            </div>
                                            <div className="flex flex-wrap items-center gap-3 text-xs text-slate-500 dark:text-slate-400">
                                                <span>
                                                    Created {new Date(token.created_at).toLocaleDateString('en-US')}
                                                </span>
                                                <span>
                                                    Last used:{' '}
                                                    {token.last_used_at
                                                        ? new Date(token.last_used_at).toLocaleString('en-US')
                                                        : 'Never'}
                                                </span>
                                                <span>
                                                    {token.expires_at
                                                        ? `Expires ${new Date(token.expires_at).toLocaleDateString('en-US')}`
                                                        : 'Never expires'}
                                                </span>
                                            </div>
                                        </div>

                                        <button
                                            type="button"
                                            disabled={isRevoking}
                                            onClick={() => handleRevoke(token)}
                                            className="inline-flex items-center gap-1.5 rounded-xl border border-rose-200 bg-white px-3 py-1.5 text-xs font-semibold text-rose-600 transition hover:bg-rose-50 active:scale-[0.98] disabled:opacity-60 dark:border-rose-900/60 dark:bg-slate-800 dark:text-rose-400 dark:hover:bg-rose-950/60"
                                        >
                                            {isRevoking ? (
                                                <Loader2 className="size-3.5 animate-spin" />
                                            ) : (
                                                <Trash2 className="size-3.5" />
                                            )}
                                            <span>{isRevoking ? 'Revoking...' : 'Revoke'}</span>
                                        </button>
                                    </div>
                                );
                            })}
                        </div>
                    )}
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900">
                    <div className="flex items-center gap-2">
                        <Terminal className="size-4 text-indigo-600 dark:text-indigo-400" />
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                            REST API v1 Quick Reference
                        </h2>
                    </div>

                    <div className="mt-4 space-y-3 text-xs">
                        <pre className="overflow-x-auto rounded-xl bg-slate-900 p-4 text-slate-100 dark:bg-slate-950">
                            {`# Create a short link
curl -X POST ${baseUrl}/api/v1/links \\
  -H "Authorization: Bearer YOUR_API_TOKEN" \\
  -H "Content-Type: application/json" \\
  -d '{"original_url":"https://example.com/launch","slug":"launch-2026"}'

# Fetch link analytics
curl "${baseUrl}/api/v1/links/1/stats?range=7d&exclude_bots=true" \\
  -H "Authorization: Bearer YOUR_API_TOKEN"`}
                        </pre>
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
