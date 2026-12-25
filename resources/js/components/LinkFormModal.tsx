import { useForm } from '@inertiajs/react';
import { ClipboardPaste, Loader2, X } from 'lucide-react';
import { useEffect } from 'react';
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
            setData({
                original_url: editingLink.original_url,
                slug: editingLink.slug,
                title: editingLink.title ?? '',
                campaign_id: editingLink.campaign ? String(editingLink.campaign.id) : '',
                custom_domain_id: editingLink.custom_domain ? String(editingLink.custom_domain.id) : '',
                tags_text: editingLink.tags?.map((t) => t.name).join(', ') ?? '',
                expires_at: toDatetimeLocal(editingLink.expires_at),
                max_clicks: editingLink.max_clicks != null ? String(editingLink.max_clicks) : '',
                password: '',
                remove_password: false,
            });
        } else {
            reset();
        }
    }, [open, editingLink]);

    useEffect(() => {
        if (!open) {
            return;
        }
        function handleKeyDown(event: KeyboardEvent) {
            if (event.key === 'Escape' && !processing) {
                onClose();
            }
        }
        window.addEventListener('keydown', handleKeyDown);
        return () => window.removeEventListener('keydown', handleKeyDown);
    }, [open, processing, onClose]);

    if (!open) {
        return null;
    }

    function appendTag(tagName: string) {
        const current = data.tags_text
            .split(',')
            .map((t) => t.trim())
            .filter(Boolean);
        if (!current.some((t) => t.toLowerCase() === tagName.toLowerCase())) {
            setData('tags_text', [...current, tagName].join(', '));
        }
    }

    async function handlePasteUrl() {
        try {
            const text = await navigator.clipboard.readText();
            if (text.trim()) {
                setData('original_url', text.trim());
            }
        } catch {
            // Clipboard permission denied or unavailable.
        }
    }

    function submit(event: React.FormEvent) {
        event.preventDefault();

        transform((current) => {
            const parsedTags = current.tags_text
                .split(',')
                .map((t) => t.trim())
                .filter(Boolean);

            return {
                original_url: current.original_url,
                slug: current.slug.trim() || null,
                title: current.title.trim() || null,
                campaign_id: current.campaign_id ? Number(current.campaign_id) : null,
                custom_domain_id: current.custom_domain_id ? Number(current.custom_domain_id) : null,
                tags: parsedTags,
                expires_at: current.expires_at ? new Date(current.expires_at).toISOString() : null,
                max_clicks: current.max_clicks.trim() ? Number(current.max_clicks) : null,
                password: current.remove_password ? null : current.password ? current.password : null,
                remove_password: current.remove_password,
            };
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

    const inputClass =
        'mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100';

    return (
        <div
            onClick={(e) => {
                if (e.target === e.currentTarget && !processing) {
                    onClose();
                }
            }}
            className="animate-fade-in fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs dark:bg-black/70"
            role="dialog"
            aria-modal="true"
            aria-label={isEditing ? 'Edit Link' : 'Create New Link'}
        >
            <div className="animate-scale-in relative max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl border border-slate-200 bg-white p-6 shadow-xl dark:border-slate-800 dark:bg-slate-900">
                {processing && (
                    <div className="pointer-events-none absolute inset-x-0 top-0 h-1 overflow-hidden rounded-t-2xl bg-indigo-100/70 dark:bg-indigo-950">
                        <div className="animate-progress-indeterminate h-full rounded-full" />
                    </div>
                )}

                <div className="flex items-center justify-between border-b border-slate-100 pb-4 dark:border-slate-800">
                    <h2 className="text-lg font-semibold text-slate-900 dark:text-white">
                        {isEditing ? 'Edit Short Link' : 'Create New Short Link'}
                    </h2>
                    <button
                        type="button"
                        onClick={onClose}
                        disabled={processing}
                        aria-label="Close modal"
                        className="rounded-lg p-1.5 text-slate-400 transition hover:bg-slate-100 hover:text-slate-600 active:scale-95 disabled:opacity-50 dark:hover:bg-slate-800 dark:hover:text-slate-200"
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
                        <div className="relative mt-1.5">
                            <input
                                id="link-original-url"
                                type="url"
                                required
                                placeholder="https://example.com/very-long-article"
                                value={data.original_url}
                                onChange={(e) => setData('original_url', e.target.value)}
                                className="w-full rounded-xl border border-slate-300 bg-white py-2.5 pr-20 pl-3.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            {data.original_url ? (
                                <button
                                    type="button"
                                    onClick={() => setData('original_url', '')}
                                    aria-label="Clear URL"
                                    className="absolute top-1/2 right-2.5 -translate-y-1/2 rounded-lg p-1 text-slate-400 transition hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-200"
                                >
                                    <X className="size-4" />
                                </button>
                            ) : (
                                <button
                                    type="button"
                                    onClick={handlePasteUrl}
                                    className="absolute top-1/2 right-2 -translate-y-1/2 inline-flex items-center gap-1 rounded-lg bg-slate-100 px-2 py-1 text-xs font-medium text-slate-600 transition hover:bg-indigo-50 hover:text-indigo-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-indigo-950/70 dark:hover:text-indigo-300"
                                >
                                    <ClipboardPaste className="size-3.5" />
                                    <span>Paste</span>
                                </button>
                            )}
                        </div>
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
                                className={inputClass}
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
                                className={inputClass}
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
                                className={inputClass}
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
                                className={inputClass}
                            />
                            {tags.length > 0 && (
                                <div className="mt-1.5 flex flex-wrap gap-1">
                                    {tags.slice(0, 6).map((t) => (
                                        <button
                                            key={t.id}
                                            type="button"
                                            onClick={() => appendTag(t.name)}
                                            className="rounded-md bg-slate-100 px-2 py-0.5 text-[11px] text-slate-600 transition hover:bg-indigo-50 hover:text-indigo-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-indigo-950/60 dark:hover:text-indigo-300"
                                        >
                                            +{t.name}
                                        </button>
                                    ))}
                                </div>
                            )}
                        </div>
                    </div>

                    {domains.length > 0 && (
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
                                className={inputClass}
                            >
                                <option value="">Default Domain</option>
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
                                className={inputClass}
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
                                className={inputClass}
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
                                className={`${inputClass} disabled:bg-slate-100 dark:disabled:bg-slate-800`}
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
                            disabled={processing}
                            className="rounded-xl border border-slate-200 px-4 py-2 text-sm font-medium text-slate-700 transition hover:bg-slate-50 active:scale-[0.98] disabled:opacity-50 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                        >
                            Cancel
                        </button>
                        <button
                            type="submit"
                            disabled={processing}
                            className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 px-5 py-2 text-sm font-medium text-white transition hover:bg-indigo-700 active:scale-[0.98] disabled:opacity-60"
                        >
                            {processing && <Loader2 className="size-4 animate-spin" />}
                            <span>{processing ? 'Saving...' : isEditing ? 'Save Changes' : 'Create Link'}</span>
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
}
