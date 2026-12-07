import { Head, router, useForm, usePage } from '@inertiajs/react';
import { CheckCircle2, Plus, Send, ShieldAlert, Trash2, Webhook } from 'lucide-react';
import { useState } from 'react';
import CopyButton from '../../components/CopyButton';
import AppLayout from '../../layouts/AppLayout';
import type { SharedProps, WebhookDeliveryItem, WebhookItem } from '../../types';

interface Props {
    webhooks: WebhookItem[];
    deliveries: WebhookDeliveryItem[];
    availableEvents: string[];
}

export default function WebhooksIndex({ webhooks, deliveries, availableEvents }: Props) {
    const page = usePage<SharedProps>();
    const newSecret = page.flash?.newWebhookSecret as string | undefined;
    const [testingId, setTestingId] = useState<number | null>(null);
    const [togglingId, setTogglingId] = useState<number | null>(null);
    const [deletingId, setDeletingId] = useState<number | null>(null);

    const webhookNames = new Map<number, string>(webhooks.map((wh) => [wh.id, wh.name]));

    const { data, setData, post, processing, errors, reset } = useForm<{
        name: string;
        url: string;
        secret: string;
        events: string[];
    }>({
        name: '',
        url: '',
        secret: '',
        events: ['link.created', 'link.clicked'],
    });

    function toggleEvent(ev: string) {
        if (data.events.includes(ev)) {
            setData(
                'events',
                data.events.filter((item) => item !== ev),
            );
        } else {
            setData('events', [...data.events, ev]);
        }
    }

    function submit(event: React.FormEvent) {
        event.preventDefault();
        post('/settings/webhooks', {
            preserveScroll: true,
            onSuccess: () => reset('name', 'url', 'secret'),
        });
    }

    function handleToggleActive(webhook: WebhookItem) {
        router.patch(
            `/settings/webhooks/${webhook.id}`,
            { is_active: !webhook.is_active },
            {
                preserveScroll: true,
                onStart: () => setTogglingId(webhook.id),
                onFinish: () => setTogglingId(null),
            },
        );
    }

    function handleSendTest(webhook: WebhookItem) {
        router.post(
            `/settings/webhooks/${webhook.id}/test`,
            {},
            {
                preserveScroll: true,
                onStart: () => setTestingId(webhook.id),
                onFinish: () => setTestingId(null),
            },
        );
    }

    function handleDelete(webhook: WebhookItem) {
        if (!window.confirm(`Delete webhook "${webhook.name}"?`)) {
            return;
        }
        router.delete(`/settings/webhooks/${webhook.id}`, {
            preserveScroll: true,
            onStart: () => setDeletingId(webhook.id),
            onFinish: () => setDeletingId(null),
        });
    }

    return (
        <AppLayout>
            <Head title="Webhooks" />
            <div className="space-y-6">
                <div>
                    <h1 className="text-2xl font-bold text-slate-900 dark:text-white">Webhooks</h1>
                    <p className="text-sm text-slate-500 dark:text-slate-400">
                        Receive real-time HMAC-SHA256 signed JSON notifications when links are created, clicked, or
                        reach their click limit.
                    </p>
                </div>

                {newSecret && (
                    <div className="rounded-2xl border border-emerald-200 bg-emerald-50 p-4 dark:border-emerald-900/60 dark:bg-emerald-950/40">
                        <p className="text-xs font-semibold text-emerald-800 dark:text-emerald-300">
                            New Webhook Signing Secret
                        </p>
                        <div className="mt-2 flex flex-wrap items-center gap-2">
                            <code className="rounded-lg bg-white px-3 py-1.5 font-mono text-xs text-slate-800 dark:bg-slate-900 dark:text-slate-100">
                                {newSecret}
                            </code>
                            <CopyButton value={newSecret} />
                        </div>
                    </div>
                )}

                <form
                    onSubmit={submit}
                    className="space-y-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900"
                >
                    <h2 className="text-sm font-semibold text-slate-900 dark:text-white">Create Webhook Endpoint</h2>
                    <div className="grid gap-4 sm:grid-cols-3">
                        <div>
                            <label
                                htmlFor="webhook-name"
                                className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                            >
                                Name
                            </label>
                            <input
                                id="webhook-name"
                                type="text"
                                required
                                placeholder="Analytics Sink"
                                value={data.name}
                                onChange={(e) => setData('name', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {errors.name && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.name}</p>
                            )}
                        </div>

                        <div>
                            <label
                                htmlFor="webhook-url"
                                className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                            >
                                Endpoint URL
                            </label>
                            <input
                                id="webhook-url"
                                type="url"
                                required
                                placeholder="https://hooks.example.com/shortify"
                                value={data.url}
                                onChange={(e) => setData('url', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {errors.url && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.url}</p>
                            )}
                        </div>

                        <div>
                            <label
                                htmlFor="webhook-secret"
                                className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                            >
                                Custom Secret (Optional, min. 16 chars)
                            </label>
                            <input
                                id="webhook-secret"
                                type="text"
                                minLength={16}
                                placeholder="Auto-generated whsec_..."
                                value={data.secret}
                                onChange={(e) => setData('secret', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {errors.secret && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.secret}</p>
                            )}
                        </div>
                    </div>

                    <div className="flex flex-wrap items-center justify-between gap-4">
                        <div className="flex flex-wrap items-center gap-4">
                            {availableEvents.map((ev) => (
                                <label
                                    key={ev}
                                    className="inline-flex cursor-pointer items-center gap-2 text-xs font-medium text-slate-700 dark:text-slate-300"
                                >
                                    <input
                                        type="checkbox"
                                        checked={data.events.includes(ev)}
                                        onChange={() => toggleEvent(ev)}
                                        className="size-4 rounded border-slate-300 text-indigo-600 dark:border-slate-700"
                                    />
                                    <code className="font-mono">{ev}</code>
                                </label>
                            ))}
                        </div>

                        <button
                            type="submit"
                            disabled={processing}
                            className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 px-5 py-2 text-sm font-semibold text-white transition hover:bg-indigo-700 disabled:opacity-60"
                        >
                            <Plus className="size-4" />
                            <span>{processing ? 'Saving...' : 'Create Webhook'}</span>
                        </button>
                    </div>
                    {errors.events && <p className="text-xs text-rose-600 dark:text-rose-400">{errors.events}</p>}
                </form>

                <div className="space-y-3">
                    {webhooks.length === 0 ? (
                        <div className="rounded-2xl border border-slate-200 bg-white p-10 text-center dark:border-slate-800 dark:bg-slate-900">
                            <Webhook className="mx-auto size-8 text-slate-400" />
                            <p className="mt-2 text-sm font-medium text-slate-700 dark:text-slate-300">
                                No webhooks created yet.
                            </p>
                        </div>
                    ) : (
                        webhooks.map((wh) => (
                            <div
                                key={wh.id}
                                className="flex flex-col justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-5 sm:flex-row sm:items-center dark:border-slate-800 dark:bg-slate-900"
                            >
                                <div className="min-w-0 space-y-1.5">
                                    <div className="flex flex-wrap items-center gap-2">
                                        <span className="font-semibold text-slate-900 dark:text-white">{wh.name}</span>
                                        <span
                                            className={`rounded-full px-2.5 py-0.5 text-[11px] font-medium ${
                                                wh.is_active
                                                    ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950/70 dark:text-emerald-300'
                                                    : 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-300'
                                            }`}
                                        >
                                            {wh.is_active ? 'Active' : 'Paused'}
                                        </span>
                                        {wh.last_status_code != null && (
                                            <span className="rounded-md bg-slate-100 px-2 py-0.5 font-mono text-[11px] text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                                                HTTP {wh.last_status_code}
                                            </span>
                                        )}
                                    </div>
                                    <p className="truncate font-mono text-xs text-slate-500 dark:text-slate-400">
                                        {wh.url}
                                    </p>
                                    <div className="flex flex-wrap items-center gap-2 text-[11px] text-slate-500 dark:text-slate-400">
                                        <span>Events: {wh.events}</span>
                                        <span>•</span>
                                        <span>Secret:</span>
                                        <code className="rounded bg-slate-100 px-1.5 py-0.5 font-mono dark:bg-slate-800">
                                            {wh.secret_preview}
                                        </code>
                                    </div>
                                    {wh.last_error && (
                                        <p className="text-xs text-rose-600 dark:text-rose-400">{wh.last_error}</p>
                                    )}
                                </div>

                                <div className="flex flex-wrap items-center gap-2">
                                    <button
                                        type="button"
                                        disabled={testingId === wh.id}
                                        onClick={() => handleSendTest(wh)}
                                        className="inline-flex items-center gap-1.5 rounded-xl border border-indigo-200 bg-indigo-50 px-3 py-1.5 text-xs font-semibold text-indigo-700 hover:bg-indigo-100 disabled:opacity-60 dark:border-indigo-800/70 dark:bg-indigo-950/60 dark:text-indigo-300"
                                    >
                                        <Send className="size-3.5" />
                                        <span>{testingId === wh.id ? 'Sending...' : 'Send Test'}</span>
                                    </button>
                                    <button
                                        type="button"
                                        disabled={togglingId === wh.id}
                                        onClick={() => handleToggleActive(wh)}
                                        className="rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-60 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                                    >
                                        {wh.is_active ? 'Pause' : 'Enable'}
                                    </button>
                                    <button
                                        type="button"
                                        disabled={deletingId === wh.id}
                                        onClick={() => handleDelete(wh)}
                                        aria-label={`Delete ${wh.name}`}
                                        className="rounded-xl border border-rose-200 bg-white p-1.5 text-rose-600 hover:bg-rose-50 disabled:opacity-60 dark:border-rose-900/60 dark:bg-slate-800 dark:text-rose-400 dark:hover:bg-rose-950/60"
                                    >
                                        <Trash2 className="size-4" />
                                    </button>
                                </div>
                            </div>
                        ))
                    )}
                </div>

                {deliveries.length > 0 && (
                    <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900">
                        <div className="border-b border-slate-200 px-5 py-3.5 dark:border-slate-800">
                            <h2 className="text-sm font-semibold text-slate-900 dark:text-white">
                                Recent Webhook Deliveries
                            </h2>
                        </div>
                        <div className="overflow-x-auto">
                            <table className="w-full text-left text-xs">
                                <thead className="bg-slate-50 text-slate-500 dark:bg-slate-950 dark:text-slate-400">
                                    <tr>
                                        <th className="px-4 py-2.5 font-medium">Webhook</th>
                                        <th className="px-4 py-2.5 font-medium">Event</th>
                                        <th className="px-4 py-2.5 font-medium">Status</th>
                                        <th className="px-4 py-2.5 font-medium">Duration</th>
                                        <th className="px-4 py-2.5 font-medium">Details</th>
                                        <th className="px-4 py-2.5 font-medium">Delivered</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                                    {deliveries.map((del) => (
                                        <tr key={del.id}>
                                            <td className="px-4 py-2.5 font-medium text-slate-800 dark:text-slate-200">
                                                {webhookNames.get(del.webhook_id) ?? `#${del.webhook_id}`}
                                            </td>
                                            <td className="px-4 py-2.5 font-mono text-slate-800 dark:text-slate-200">
                                                {del.event_type}
                                            </td>
                                            <td className="px-4 py-2.5">
                                                {del.succeeded ? (
                                                    <span className="inline-flex items-center gap-1 rounded-full bg-emerald-100 px-2 py-0.5 text-[11px] font-medium text-emerald-800 dark:bg-emerald-950/70 dark:text-emerald-300">
                                                        <CheckCircle2 className="size-3" />
                                                        {del.status_code ?? 200}
                                                    </span>
                                                ) : (
                                                    <span className="inline-flex items-center gap-1 rounded-full bg-rose-100 px-2 py-0.5 text-[11px] font-medium text-rose-800 dark:bg-rose-950/70 dark:text-rose-300">
                                                        <ShieldAlert className="size-3" />
                                                        {del.status_code ?? 'Error'}
                                                    </span>
                                                )}
                                            </td>
                                            <td className="px-4 py-2.5 text-slate-500 dark:text-slate-400">
                                                {del.duration_ms} ms
                                            </td>
                                            <td className="max-w-xs truncate px-4 py-2.5 text-slate-600 dark:text-slate-300">
                                                {del.error_message ? (
                                                    <span className="text-rose-600 dark:text-rose-400">
                                                        {del.error_message}
                                                    </span>
                                                ) : (
                                                    (del.response_excerpt ?? 'OK')
                                                )}
                                            </td>
                                            <td className="px-4 py-2.5 whitespace-nowrap text-slate-500 dark:text-slate-400">
                                                {new Date(del.delivered_at).toLocaleString('en-US')}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
