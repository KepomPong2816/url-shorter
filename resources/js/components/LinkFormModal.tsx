import { useForm } from '@inertiajs/react';
import { X } from 'lucide-react';
import { useEffect, useState } from 'react';
import type { CampaignItem, CustomDomainItem, LinkItem, TagItem } from '../types';

interface LinkFormModalProps {
    open: boolean;
    editingLink?: LinkItem | null;
    campaigns?: CampaignItem[];
    tags?: TagItem[];
    domains?: CustomDomainItem[];
    onClose: () => void;
}

function toDatetimeLocal(iso: string | null): string {
    if (!iso) {
        return '';
    }
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) {
        return '';
    }
    const offsetMs = date.getTimezoneOffset() * 60000;
    return new Date(date.getTime() - offsetMs).toISOString().slice(0, 16);
}

export default function LinkFormModal({
    open,
    editingLink = null,
    campaigns = [],
    tags = [],
    domains = [],
    onClose,
}: LinkFormModalProps) {
    const isEditing = editingLink !== null;
    const [initialExpiresAt, setInitialExpiresAt] = useState('');
    const [initialCustomDomainId, setInitialCustomDomainId] = useState('');

    const { data, setData, post, patch, processing, errors, reset, clearErrors, transform } = useForm({
        original_url: '',
        slug: '',
        title: '',
        campaign_id: '',
        custom_domain_id: '',
        tags_text: '',
        expires_at: '',
        max_clicks: '',
        password: '',
        remove_password: false,
    });

    useEffect(() => {
        if (!open) {
            return;
        }
        clearErrors();
        if (editingLink) {
            const formattedExpiry = toDatetimeLocal(editingLink.expires_at);
            const domainID = editingLink.custom_domain ? String(editingLink.custom_domain.id) : '';
            setInitialExpiresAt(formattedExpiry);
            setInitialCustomDomainId(domainID);
            setData({
                original_url: editingLink.original_url,
                slug: editingLink.slug,
                title: editingLink.title ?? '',
                campaign_id: editingLink.campaign ? String(editingLink.campaign.id) : '',
                custom_domain_id: domainID,
                tags_text: editingLink.tags?.map((t) => t.name).join(', ') ?? '',
                expires_at: formattedExpiry,
                max_clicks: editingLink.max_clicks != null ? String(editingLink.max_clicks) : '',
                password: '',
                remove_password: false,
            });
        } else {
            setInitialExpiresAt('');
            setInitialCustomDomainId('');
            reset();
        }
    }, [open, editingLink]);

    useEffect(() => {
        if (!open) {
            return;
        }
        const handleKeyDown = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                onClose();
            }
        };
        window.addEventListener('keydown', handleKeyDown);
        return () => window.removeEventListener('keydown', handleKeyDown);
    }, [open, onClose]);

    if (!open) {
        return null;
    }

    const boundDomainMissing =
        Boolean(editingLink?.custom_domain) && !domains.some((dom) => dom.id === editingLink?.custom_domain?.id);
    const showDomainField = domains.length > 0 || boundDomainMissing || Boolean(errors.custom_domain_id);

    function appendTag(tagName: string) {
        const current = data.tags_text
            .split(',')
            .map((t) => t.trim())
            .filter(Boolean);
        if (!current.some((t) => t.toLowerCase() === tagName.toLowerCase())) {
            setData('tags_text', [...current, tagName].join(', '));
        }
    }

    function submit(event: React.FormEvent) {
        event.preventDefault();

        transform((current) => {
            const parsedTags = current.tags_text
                .split(',')
                .map((t) => t.trim())
                .filter(Boolean);

            const payload: Record<string, unknown> = {
                original_url: current.original_url,
                slug: current.slug.trim() || null,
                title: current.title.trim() || null,
                campaign_id: current.campaign_id ? Number(current.campaign_id) : null,
                tags: parsedTags,
                max_clicks: current.max_clicks.trim() ? Number(current.max_clicks) : null,
                password: current.remove_password ? null : current.password || null,
                remove_password: current.remove_password,
            };

            if (!isEditing || current.expires_at !== initialExpiresAt) {
                payload.expires_at = current.expires_at ? new Date(current.expires_at).toISOString() : null;
            }

            if (!isEditing || current.custom_domain_id !== initialCustomDomainId) {
                payload.custom_domain_id = current.custom_domain_id ? Number(current.custom_domain_id) : null;
            }

            return payload;
        });

        const options = {
            preserveScroll: true,
            onSuccess: () => {
                onClose();
            },
        };

        if (isEditing && editingLink) {
            patch(`/links/${editingLink.id}`, options);
        } else {
            post('/links', options);
        }
    }

    return (
        <div
            className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs dark:bg-black/70"
            role="dialog"
            aria-modal="true"
            aria-labelledby="link-form-modal-title"
            onClick={(event) => {
                if (event.target === event.currentTarget) {
                    onClose();
                }
            }}
        >
            <div className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl border border-slate-200 bg-white p-6 shadow-xl dark:border-slate-800 dark:bg-slate-900">
                <div className="flex items-center justify-between border-b border-slate-100 pb-4 dark:border-slate-800">
                    <h2 id="link-form-modal-title" className="text-lg font-semibold text-slate-900 dark:text-white">
                        {isEditing ? 'Edit Short Link' : 'Create New Short Link'}
                    </h2>
                    <button
                        type="button"
                        onClick={onClose}
                        aria-label="Close modal"
                        className="rounded-lg p-1.5 text-slate-400 transition hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-200"
                    >
                        <X className="size-5" />
                    </button>
                </div>

                <form onSubmit={submit} className="mt-4 space-y-4">
                    <div>
                        <label
                            htmlFor="link-original-url"
                            className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                        >
                            Destination URL
                        </label>
                        <input
                            id="link-original-url"
                            type="url"
                            required
                            placeholder="https://example.com/very-long-article"
                            value={data.original_url}
                            onChange={(e) => setData('original_url', e.target.value)}
                            className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                        />
                        {errors.original_url && (
                            <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.original_url}</p>
                        )}
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2">
                        <div>
                            <label
                                htmlFor="link-slug"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                Custom Alias {isEditing ? '' : '(Optional)'}
                            </label>
                            <input
                                id="link-slug"
                                type="text"
                                placeholder="summer-promo-2026"
                                value={data.slug}
                                onChange={(e) => setData('slug', e.target.value)}
                                className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {errors.slug && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.slug}</p>
                            )}
                        </div>

                        <div>
                            <label
                                htmlFor="link-title"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                Title / Label (Optional)
                            </label>
                            <input
                                id="link-title"
                                type="text"
                                placeholder="Instagram Campaign"
                                value={data.title}
                                onChange={(e) => setData('title', e.target.value)}
                                className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            <p className="mt-1 text-[11px] text-slate-500 dark:text-slate-400">
                                Leave blank to auto-fetch the page title in the background.
                            </p>
                            {errors.title && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.title}</p>
                            )}
                        </div>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2">
                        <div>
                            <label
                                htmlFor="link-campaign"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                Campaign / Folder (Optional)
                            </label>
                            <select
                                id="link-campaign"
                                value={data.campaign_id}
                                onChange={(e) => setData('campaign_id', e.target.value)}
                                className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            >
                                <option value="">No Campaign</option>
                                {campaigns.map((camp) => (
                                    <option key={camp.id} value={String(camp.id)}>
                                        {camp.name}
                                    </option>
                                ))}
                            </select>
                        </div>

                        <div>
                            <label
                                htmlFor="link-tags"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                Tags (comma-separated)
                            </label>
                            <input
                                id="link-tags"
                                type="text"
                                placeholder="e.g. instagram, promo"
                                value={data.tags_text}
                                onChange={(e) => setData('tags_text', e.target.value)}
                                className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {tags.length > 0 && (
                                <div className="mt-1.5 flex flex-wrap gap-1">
                                    {tags.slice(0, 6).map((t) => (
                                        <button
                                            key={t.id}
                                            type="button"
                                            onClick={() => appendTag(t.name)}
                                            className="rounded-md bg-slate-100 px-2 py-0.5 text-[11px] text-slate-600 hover:bg-indigo-50 hover:text-indigo-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-indigo-950/60 dark:hover:text-indigo-300"
                                        >
                                            +{t.name}
                                        </button>
                                    ))}
                                </div>
                            )}
                        </div>
                    </div>

                    {showDomainField && (
                        <div>
                            <label
                                htmlFor="link-custom-domain"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                Branded Domain (Optional)
                            </label>
                            <select
                                id="link-custom-domain"
                                value={data.custom_domain_id}
                                onChange={(e) => setData('custom_domain_id', e.target.value)}
                                className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            >
                                <option value="">Default Domain</option>
                                {boundDomainMissing && editingLink?.custom_domain && (
                                    <option value={String(editingLink.custom_domain.id)}>
                                        {editingLink.custom_domain.domain} ({editingLink.custom_domain.status})
                                    </option>
                                )}
                                {domains.map((dom) => (
                                    <option key={dom.id} value={String(dom.id)}>
                                        {dom.domain}
                                    </option>
                                ))}
                            </select>
                            {errors.custom_domain_id && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">
                                    {errors.custom_domain_id}
                                </p>
                            )}
                        </div>
                    )}

                    <div className="grid gap-4 sm:grid-cols-3">
                        <div>
                            <label
                                htmlFor="link-expires-at"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                Expiration (Optional)
                            </label>
                            <input
                                id="link-expires-at"
                                type="datetime-local"
                                value={data.expires_at}
                                onChange={(e) => setData('expires_at', e.target.value)}
                                className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {errors.expires_at && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.expires_at}</p>
                            )}
                        </div>

                        <div>
                            <label
                                htmlFor="link-max-clicks"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                Max Click Limit (Optional)
                            </label>
                            <input
                                id="link-max-clicks"
                                type="number"
                                min={1}
                                placeholder="Unlimited"
                                value={data.max_clicks}
                                onChange={(e) => setData('max_clicks', e.target.value)}
                                className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {errors.max_clicks && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.max_clicks}</p>
                            )}
                        </div>

                        <div>
                            <label
                                htmlFor="link-password"
                                className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                            >
                                {isEditing && editingLink?.has_password
                                    ? 'New Password (Optional)'
                                    : 'Password Protection (Optional)'}
                            </label>
                            <input
                                id="link-password"
                                type="password"
                                placeholder={
                                    isEditing && editingLink?.has_password
                                        ? 'Leave blank to keep current'
                                        : 'Min. 4 characters'
                                }
                                value={data.password}
                                disabled={data.remove_password}
                                onChange={(e) => setData('password', e.target.value)}
                                className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 disabled:bg-slate-100 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:disabled:bg-slate-800"
                            />
                            {errors.password && (
                                <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.password}</p>
                            )}
                        </div>
                    </div>

                    {isEditing && editingLink?.has_password && (
                        <label className="flex items-center gap-2 text-sm text-slate-700 dark:text-slate-300">
                            <input
                                type="checkbox"
                                checked={data.remove_password}
                                onChange={(e) => setData('remove_password', e.target.checked)}
                                className="size-4 rounded border-slate-300 text-indigo-600 dark:border-slate-700"
                            />
                            <span>Remove password protection from this link</span>
                        </label>
                    )}

                    <div className="flex items-center justify-end gap-3 border-t border-slate-100 pt-4 dark:border-slate-800">
                        <button
                            type="button"
                            onClick={onClose}
                            className="rounded-xl border border-slate-200 px-4 py-2 text-sm font-medium text-slate-700 transition hover:bg-slate-50 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                        >
                            Cancel
                        </button>
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-xl bg-indigo-600 px-5 py-2 text-sm font-medium text-white transition hover:bg-indigo-700 disabled:opacity-60"
                        >
                            {processing ? 'Saving...' : isEditing ? 'Save Changes' : 'Create Link'}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
}
