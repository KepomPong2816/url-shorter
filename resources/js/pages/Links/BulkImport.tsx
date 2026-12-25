import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { ArrowLeft, CheckCircle2, Download, FileSpreadsheet, Loader2, Upload, XCircle } from 'lucide-react';
import { useRef } from 'react';
import CopyButton from '../../components/CopyButton';
import AppLayout from '../../layouts/AppLayout';
import type { BulkImportSummary, CampaignItem, SharedProps, TagItem } from '../../types';

interface Props {
    campaigns: CampaignItem[];
    tags: TagItem[];
}

export default function BulkImport({ campaigns, tags }: Props) {
    const page = usePage<SharedProps>();
    const summary = page.flash?.bulkSummary as BulkImportSummary | undefined;
    const fileInputRef = useRef<HTMLInputElement>(null);

    const { data, setData, post, processing, errors, reset } = useForm<{
        file: File | null;
        csv_text: string;
        campaign_id: string;
        tags: string;
    }>({
        file: null,
        csv_text: '',
        campaign_id: '',
        tags: '',
    });

    function submit(event: React.FormEvent) {
        event.preventDefault();
        post('/links/bulk', {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                reset('file', 'csv_text');
                if (fileInputRef.current) {
                    fileInputRef.current.value = '';
                }
            },
        });
    }

    return (
        <AppLayout>
            <Head title="Bulk Import" />

            <div className="space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div className="space-y-1">
                        <Link
                            href="/links"
                            className="inline-flex items-center gap-1.5 text-xs font-medium text-slate-500 transition hover:text-slate-900 dark:text-slate-400 dark:hover:text-white"
                        >
                            <ArrowLeft className="size-3.5" />
                            <span>Back to My Links</span>
                        </Link>
                        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">
                            Bulk URL Shortening (CSV Import)
                        </h1>
                        <p className="text-sm text-slate-500 dark:text-slate-400">
                            Shorten up to 200 URLs at once by uploading a CSV file or pasting rows directly.
                        </p>
                    </div>

                    <a
                        href="/links/bulk/template"
                        className="inline-flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-slate-700 transition hover:bg-slate-50 active:scale-[0.98] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                    >
                        <Download className="size-4" />
                        <span>Download CSV Template</span>
                    </a>
                </div>

                <form
                    onSubmit={submit}
                    className="relative space-y-5 overflow-hidden rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-slate-800 dark:bg-slate-900"
                >
                    {processing && (
                        <div className="pointer-events-none absolute inset-x-0 top-0 h-1 overflow-hidden bg-indigo-100/70 dark:bg-indigo-950">
                            <div className="animate-progress-indeterminate h-full rounded-full" />
                        </div>
                    )}

                    <div className="grid gap-5 lg:grid-cols-2">
                        <div>
                            <label
                                htmlFor="csv-file"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                Upload CSV File (max 2 MB)
                            </label>
                            <div className="mt-2 flex flex-col items-center justify-center rounded-xl border-2 border-dashed border-slate-300 bg-slate-50/60 p-6 text-center transition hover:border-indigo-400 dark:border-slate-700 dark:bg-slate-950/60 dark:hover:border-indigo-600">
                                <FileSpreadsheet className="size-8 text-indigo-500" />
                                <input
                                    ref={fileInputRef}
                                    id="csv-file"
                                    type="file"
                                    accept=".csv,text/csv"
                                    onChange={(e) => setData('file', e.target.files?.[0] ?? null)}
                                    className="mt-3 block w-full text-xs text-slate-600 file:mr-3 file:rounded-lg file:border-0 file:bg-indigo-600 file:px-3 file:py-1.5 file:text-xs file:font-semibold file:text-white hover:file:bg-indigo-700 dark:text-slate-300"
                                />
                                {data.file && (
                                    <p className="mt-2 text-xs font-medium text-emerald-600 dark:text-emerald-400">
                                        Selected: {data.file.name}
                                    </p>
                                )}
                            </div>
                            {errors.file && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.file}</p>
                            )}
                        </div>

                        <div>
                            <label
                                htmlFor="csv-text"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                Or Paste URLs / CSV Rows
                            </label>
                            <textarea
                                id="csv-text"
                                rows={6}
                                value={data.csv_text}
                                onChange={(e) => setData('csv_text', e.target.value)}
                                placeholder={`original_url,slug,title,campaign,tags\nhttps://example.com/a,promo-a,Promo A,Q4,social|ig\nhttps://example.com/b,,Landing B,,`}
                                className="mt-2 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 font-mono text-xs text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {errors.csv_text && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.csv_text}</p>
                            )}
                        </div>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2">
                        <div>
                            <label
                                htmlFor="default-campaign"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                Default Campaign (Optional)
                            </label>
                            <select
                                id="default-campaign"
                                value={data.campaign_id}
                                onChange={(e) => setData('campaign_id', e.target.value)}
                                className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-700 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            >
                                <option value="">None (use CSV campaign column if present)</option>
                                {campaigns.map((c) => (
                                    <option key={c.id} value={String(c.id)}>
                                        {c.name}
                                    </option>
                                ))}
                            </select>
                            {errors.campaign_id && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.campaign_id}</p>
                            )}
                        </div>

                        <div>
                            <label
                                htmlFor="default-tags"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                Default Tags (comma-separated, optional)
                            </label>
                            <input
                                id="default-tags"
                                type="text"
                                value={data.tags}
                                onChange={(e) => setData('tags', e.target.value)}
                                placeholder="e.g. newsletter, q4-2026"
                                className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {tags.length > 0 && (
                                <p className="mt-1 text-[11px] text-slate-500 dark:text-slate-400">
                                    Existing tags:{' '}
                                    {tags
                                        .slice(0, 6)
                                        .map((t) => `#${t.name}`)
                                        .join(' ')}
                                </p>
                            )}
                        </div>
                    </div>

                    <div className="flex justify-end border-t border-slate-100 pt-4 dark:border-slate-800">
                        <button
                            type="submit"
                            disabled={processing}
                            className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 px-5 py-2.5 text-sm font-semibold text-white shadow-xs transition hover:bg-indigo-700 active:scale-[0.98] disabled:opacity-60"
                        >
                            {processing ? <Loader2 className="size-4 animate-spin" /> : <Upload className="size-4" />}
                            <span>{processing ? 'Importing...' : 'Start Bulk Shorten'}</span>
                        </button>
                    </div>
                </form>

                {summary && (
                    <div className="animate-slide-up space-y-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-slate-800 dark:bg-slate-900">
                        <div className="flex flex-wrap items-center justify-between gap-4">
                            <h2 className="text-base font-semibold text-slate-900 dark:text-white">Import Summary</h2>
                            <div className="flex flex-wrap items-center gap-3 text-xs font-semibold">
                                <span className="rounded-lg bg-slate-100 px-3 py-1 text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                                    Total Rows: {summary.total_rows}
                                </span>
                                <span className="rounded-lg bg-emerald-100 px-3 py-1 text-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300">
                                    Created: {summary.created_count}
                                </span>
                                <span className="rounded-lg bg-rose-100 px-3 py-1 text-rose-800 dark:bg-rose-950/60 dark:text-rose-300">
                                    Skipped: {summary.failed_count}
                                </span>
                            </div>
                        </div>

                        <div className="overflow-x-auto">
                            <table className="w-full text-left text-xs">
                                <thead className="border-b border-slate-200 text-slate-500 uppercase dark:border-slate-800 dark:text-slate-400">
                                    <tr>
                                        <th className="py-2 pr-3">Row</th>
                                        <th className="py-2 pr-3">Status</th>
                                        <th className="py-2 pr-3">Short URL</th>
                                        <th className="py-2 pr-3">Original URL</th>
                                        <th className="py-2">Notes</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                                    {summary.results.map((r) => (
                                        <tr key={r.row}>
                                            <td className="py-2.5 pr-3 font-mono text-slate-500">#{r.row}</td>
                                            <td className="py-2.5 pr-3">
                                                {r.status === 'created' ? (
                                                    <span className="inline-flex items-center gap-1 text-emerald-700 dark:text-emerald-400">
                                                        <CheckCircle2 className="size-3.5" />
                                                        Created
                                                    </span>
                                                ) : (
                                                    <span className="inline-flex items-center gap-1 text-rose-600 dark:text-rose-400">
                                                        <XCircle className="size-3.5" />
                                                        Skipped
                                                    </span>
                                                )}
                                            </td>
                                            <td className="py-2.5 pr-3">
                                                {r.short_url ? (
                                                    <div className="flex items-center gap-2">
                                                        <span className="font-semibold text-indigo-600 dark:text-indigo-400">
                                                            {r.short_url}
                                                        </span>
                                                        <CopyButton value={r.short_url} />
                                                    </div>
                                                ) : (
                                                    <span className="text-slate-400">—</span>
                                                )}
                                            </td>
                                            <td className="max-w-xs truncate py-2.5 pr-3 text-slate-600 dark:text-slate-300">
                                                {r.original_url || '—'}
                                            </td>
                                            <td className="py-2.5 text-slate-500 dark:text-slate-400">
                                                {r.error ? (
                                                    <span className="text-rose-600 dark:text-rose-400">{r.error}</span>
                                                ) : (
                                                    [r.campaign, r.tags].filter(Boolean).join(' · ') || 'OK'
                                                )}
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
