import { Form, Head, Link, router, useForm } from '@inertiajs/react';
import { FolderKanban, Loader2, Pencil, Plus, Tag, Trash2, X } from 'lucide-react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import type { CampaignItem, TagItem } from '../../types';

interface Props {
    campaigns: CampaignItem[];
    tags: TagItem[];
}

const colorOptions = [
    {
        value: 'indigo',
        label: 'Indigo',
        badge: 'bg-indigo-100 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300',
    },
    {
        value: 'emerald',
        label: 'Emerald',
        badge: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/70 dark:text-emerald-300',
    },
    { value: 'sky', label: 'Sky', badge: 'bg-sky-100 text-sky-700 dark:bg-sky-950/70 dark:text-sky-300' },
    { value: 'amber', label: 'Amber', badge: 'bg-amber-100 text-amber-800 dark:bg-amber-950/70 dark:text-amber-300' },
    { value: 'rose', label: 'Rose', badge: 'bg-rose-100 text-rose-700 dark:bg-rose-950/70 dark:text-rose-300' },
    {
        value: 'violet',
        label: 'Violet',
        badge: 'bg-violet-100 text-violet-700 dark:bg-violet-950/70 dark:text-violet-300',
    },
    { value: 'slate', label: 'Slate', badge: 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-300' },
];

export function badgeClassForColor(color?: string): string {
    return (
        colorOptions.find((opt) => opt.value === color)?.badge ??
        'bg-indigo-100 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
    );
}

export default function CampaignsIndex({ campaigns, tags }: Props) {
    const [editingCampaignId, setEditingCampaignId] = useState<number | null>(null);
    const [deletingCampaignId, setDeletingCampaignId] = useState<number | null>(null);
    const [deletingTagId, setDeletingTagId] = useState<number | null>(null);

    const editForm = useForm({
        name: '',
        description: '',
        color: 'indigo',
    });

    function startEdit(campaign: CampaignItem) {
        editForm.clearErrors();
        editForm.setData({
            name: campaign.name,
            description: campaign.description ?? '',
            color: campaign.color || 'indigo',
        });
        setEditingCampaignId(campaign.id);
    }

    function submitEdit(event: React.FormEvent) {
        event.preventDefault();
        if (editingCampaignId === null) return;

        editForm.transform((current) => ({
            name: current.name,
            description: current.description.trim() || null,
            color: current.color,
        }));

        editForm.patch(`/campaigns/${editingCampaignId}`, {
            preserveScroll: true,
            onSuccess: () => setEditingCampaignId(null),
        });
    }

    function handleDeleteCampaign(campaign: CampaignItem) {
        if (!window.confirm(`Delete campaign "${campaign.name}"? Links inside this campaign will not be deleted.`)) {
            return;
        }
        setDeletingCampaignId(campaign.id);
        router.delete(`/campaigns/${campaign.id}`, {
            preserveScroll: true,
            onFinish: () => setDeletingCampaignId(null),
        });
    }

    function handleDeleteTag(tag: TagItem) {
        if (!window.confirm(`Delete tag "${tag.name}"?`)) {
            return;
        }
        setDeletingTagId(tag.id);
        router.delete(`/tags/${tag.id}`, {
            preserveScroll: true,
            onFinish: () => setDeletingTagId(null),
        });
    }

    return (
        <AppLayout>
            <Head title="Campaigns & Tags" />

            <div className="space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <h1 className="text-2xl font-bold text-slate-900 dark:text-white">Campaigns &amp; Tags</h1>
                        <p className="text-sm text-slate-500 dark:text-slate-400">
                            Organize short links into campaign folders and multi-label tags for quick filtering.
                        </p>
                    </div>
                    <Link
                        href="/links"
                        className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-sm font-medium text-slate-700 transition hover:bg-slate-50 active:scale-[0.98] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                    >
                        Back to My Links
                    </Link>
                </div>

                <div className="grid gap-6 lg:grid-cols-2">
                    <div className="space-y-5">
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900">
                            <div className="flex items-center gap-2">
                                <FolderKanban className="size-4 text-indigo-600 dark:text-indigo-400" />
                                <h2 className="text-base font-semibold text-slate-900 dark:text-white">New Campaign</h2>
                            </div>

                            <Form action="/campaigns" method="post" resetOnSuccess className="mt-4 space-y-3">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="grid gap-3 sm:grid-cols-[1fr_140px]">
                                            <div>
                                                <input
                                                    name="name"
                                                    type="text"
                                                    required
                                                    aria-label="Campaign name"
                                                    placeholder="e.g. Ramadan 2026"
                                                    className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                                />
                                                {errors.name && (
                                                    <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">
                                                        {errors.name}
                                                    </p>
                                                )}
                                            </div>

                                            <select
                                                name="color"
                                                defaultValue="indigo"
                                                aria-label="Campaign color"
                                                className="rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm text-slate-700 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                            >
                                                {colorOptions.map((c) => (
                                                    <option key={c.value} value={c.value}>
                                                        {c.label}
                                                    </option>
                                                ))}
                                            </select>
                                        </div>

                                        <input
                                            name="description"
                                            type="text"
                                            aria-label="Campaign description"
                                            placeholder="Optional description..."
                                            className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                        />
                                        {errors.description && (
                                            <p className="text-xs text-rose-600 dark:text-rose-400">
                                                {errors.description}
                                            </p>
                                        )}

                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 px-4 py-2 text-sm font-semibold text-white shadow-xs transition hover:bg-indigo-700 active:scale-[0.98] disabled:opacity-60"
                                        >
                                            {processing ? (
                                                <Loader2 className="size-4 animate-spin" />
                                            ) : (
                                                <Plus className="size-4" />
                                            )}
                                            <span>{processing ? 'Creating...' : 'Create Campaign'}</span>
                                        </button>
                                    </>
                                )}
                            </Form>
                        </div>

                        <div className="rounded-2xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900">
                            <div className="border-b border-slate-200 px-5 py-4 dark:border-slate-800">
                                <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                                    Your Campaigns ({campaigns.length})
                                </h2>
                            </div>

                            {campaigns.length === 0 ? (
                                <p className="px-5 py-8 text-center text-sm text-slate-500 dark:text-slate-400">
                                    No campaigns yet. Create one above to organize your links.
                                </p>
                            ) : (
                                <div className="divide-y divide-slate-100 dark:divide-slate-800">
                                    {campaigns.map((camp) => (
                                        <div key={camp.id} className="p-4">
                                            {editingCampaignId === camp.id ? (
                                                <form onSubmit={submitEdit} className="space-y-2.5">
                                                    <div className="flex items-center gap-2">
                                                        <input
                                                            type="text"
                                                            required
                                                            aria-label="Edit campaign name"
                                                            value={editForm.data.name}
                                                            onChange={(e) => editForm.setData('name', e.target.value)}
                                                            className="grow rounded-xl border border-slate-300 bg-white px-3 py-1.5 text-sm transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                                        />
                                                        <select
                                                            aria-label="Edit campaign color"
                                                            value={editForm.data.color}
                                                            onChange={(e) => editForm.setData('color', e.target.value)}
                                                            className="rounded-xl border border-slate-300 bg-white px-2.5 py-1.5 text-xs transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                                        >
                                                            {colorOptions.map((c) => (
                                                                <option key={c.value} value={c.value}>
                                                                    {c.label}
                                                                </option>
                                                            ))}
                                                        </select>
                                                    </div>
                                                    {editForm.errors.name && (
                                                        <p className="text-xs text-rose-600 dark:text-rose-400">
                                                            {editForm.errors.name}
                                                        </p>
                                                    )}
                                                    <input
                                                        type="text"
                                                        aria-label="Edit campaign description"
                                                        value={editForm.data.description}
                                                        onChange={(e) =>
                                                            editForm.setData('description', e.target.value)
                                                        }
                                                        placeholder="Description (optional)"
                                                        className="w-full rounded-xl border border-slate-300 bg-white px-3 py-1.5 text-xs transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                                    />
                                                    {editForm.errors.description && (
                                                        <p className="text-xs text-rose-600 dark:text-rose-400">
                                                            {editForm.errors.description}
                                                        </p>
                                                    )}
                                                    <div className="flex items-center gap-2">
                                                        <button
                                                            type="submit"
                                                            disabled={editForm.processing}
                                                            className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-600 px-3 py-1 text-xs font-semibold text-white transition hover:bg-indigo-700 active:scale-[0.98] disabled:opacity-60"
                                                        >
                                                            {editForm.processing && (
                                                                <Loader2 className="size-3 animate-spin" />
                                                            )}
                                                            <span>{editForm.processing ? 'Saving...' : 'Save'}</span>
                                                        </button>
                                                        <button
                                                            type="button"
                                                            disabled={editForm.processing}
                                                            onClick={() => setEditingCampaignId(null)}
                                                            className="rounded-lg border border-slate-200 px-3 py-1 text-xs text-slate-600 transition hover:bg-slate-50 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                                                        >
                                                            Cancel
                                                        </button>
                                                    </div>
                                                </form>
                                            ) : (
                                                <div className="flex items-start justify-between gap-3">
                                                    <div className="min-w-0 space-y-1">
                                                        <div className="flex flex-wrap items-center gap-2">
                                                            <span
                                                                className={`rounded-lg px-2.5 py-0.5 text-xs font-semibold ${badgeClassForColor(camp.color)}`}
                                                            >
                                                                {camp.name}
                                                            </span>
                                                            <Link
                                                                href={`/links?campaign=${camp.slug}`}
                                                                className="text-xs font-medium text-indigo-600 hover:underline dark:text-indigo-400"
                                                            >
                                                                {camp.links_count} links
                                                            </Link>
                                                        </div>
                                                        {camp.description && (
                                                            <p className="text-xs text-slate-500 dark:text-slate-400">
                                                                {camp.description}
                                                            </p>
                                                        )}
                                                    </div>

                                                    <div className="flex shrink-0 items-center gap-1.5">
                                                        <button
                                                            type="button"
                                                            onClick={() => startEdit(camp)}
                                                            disabled={deletingCampaignId === camp.id}
                                                            aria-label={`Edit ${camp.name}`}
                                                            className="rounded-lg border border-slate-200 p-1.5 text-slate-600 transition hover:bg-slate-100 active:scale-95 disabled:opacity-60 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                                                        >
                                                            <Pencil className="size-3.5" />
                                                        </button>
                                                        <button
                                                            type="button"
                                                            onClick={() => handleDeleteCampaign(camp)}
                                                            disabled={deletingCampaignId === camp.id}
                                                            aria-label={`Delete ${camp.name}`}
                                                            className="rounded-lg border border-rose-200 p-1.5 text-rose-600 transition hover:bg-rose-50 active:scale-95 disabled:opacity-60 dark:border-rose-900/60 dark:text-rose-400 dark:hover:bg-rose-950/60"
                                                        >
                                                            {deletingCampaignId === camp.id ? (
                                                                <Loader2 className="size-3.5 animate-spin" />
                                                            ) : (
                                                                <Trash2 className="size-3.5" />
                                                            )}
                                                        </button>
                                                    </div>
                                                </div>
                                            )}
                                        </div>
                                    ))}
                                </div>
                            )}
                        </div>
                    </div>

                    <div className="space-y-5">
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900">
                            <div className="flex items-center gap-2">
                                <Tag className="size-4 text-emerald-600 dark:text-emerald-400" />
                                <h2 className="text-base font-semibold text-slate-900 dark:text-white">New Tag</h2>
                            </div>

                            <Form action="/tags" method="post" resetOnSuccess className="mt-4 space-y-3">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="grid gap-3 sm:grid-cols-[1fr_140px]">
                                            <div>
                                                <input
                                                    name="name"
                                                    type="text"
                                                    required
                                                    aria-label="Tag name"
                                                    placeholder="e.g. instagram, vip, affiliate"
                                                    className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                                />
                                                {errors.name && (
                                                    <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">
                                                        {errors.name}
                                                    </p>
                                                )}
                                            </div>

                                            <select
                                                name="color"
                                                defaultValue="slate"
                                                aria-label="Tag color"
                                                className="rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm text-slate-700 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                            >
                                                {colorOptions.map((c) => (
                                                    <option key={c.value} value={c.value}>
                                                        {c.label}
                                                    </option>
                                                ))}
                                            </select>
                                        </div>

                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="inline-flex items-center gap-1.5 rounded-xl bg-emerald-600 px-4 py-2 text-sm font-semibold text-white shadow-xs transition hover:bg-emerald-700 active:scale-[0.98] disabled:opacity-60"
                                        >
                                            {processing ? (
                                                <Loader2 className="size-4 animate-spin" />
                                            ) : (
                                                <Plus className="size-4" />
                                            )}
                                            <span>{processing ? 'Creating...' : 'Create Tag'}</span>
                                        </button>
                                    </>
                                )}
                            </Form>
                        </div>

                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900">
                            <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                                Your Tags ({tags.length})
                            </h2>

                            {tags.length === 0 ? (
                                <p className="py-8 text-center text-sm text-slate-500 dark:text-slate-400">
                                    No tags created yet. Tags are also auto-created when importing or tagging links.
                                </p>
                            ) : (
                                <div className="mt-4 flex flex-wrap gap-2">
                                    {tags.map((tag) => (
                                        <div
                                            key={tag.id}
                                            className={`inline-flex items-center gap-2 rounded-full px-3 py-1.5 text-xs font-medium ${badgeClassForColor(tag.color)}`}
                                        >
                                            <Link href={`/links?tag=${tag.slug}`} className="hover:underline">
                                                #{tag.name} ({tag.links_count})
                                            </Link>
                                            <button
                                                type="button"
                                                disabled={deletingTagId === tag.id}
                                                onClick={() => handleDeleteTag(tag)}
                                                aria-label={`Delete tag ${tag.name}`}
                                                className="rounded-full p-0.5 opacity-70 transition hover:opacity-100 disabled:opacity-50"
                                            >
                                                {deletingTagId === tag.id ? (
                                                    <Loader2 className="size-3.5 animate-spin" />
                                                ) : (
                                                    <X className="size-3.5" />
                                                )}
                                            </button>
                                        </div>
                                    ))}
                                </div>
                            )}
                        </div>
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
