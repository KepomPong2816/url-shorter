import { router, useForm } from '@inertiajs/react';
import { GitBranch, Pause, Play, Plus, Smartphone, Split, Trash2 } from 'lucide-react';
import type { LinkTargetItem } from '../types';

interface Props {
    linkId: number;
    defaultUrl: string;
    targets: LinkTargetItem[];
}

const deviceOptions = [
    { value: 'ios', label: 'iOS (iPhone / iPad)' },
    { value: 'android', label: 'Android' },
    { value: 'mobile', label: 'Any Mobile' },
    { value: 'desktop', label: 'Desktop' },
    { value: 'tablet', label: 'Tablet' },
];

export default function LinkTargetsPanel({ linkId, defaultUrl, targets }: Props) {
    const { data, setData, post, processing, errors, reset, clearErrors, transform } = useForm({
        rule_type: 'device' as 'device' | 'split',
        match_value: 'ios',
        label: '',
        target_url: '',
        weight: 50,
        priority: 0,
    });

    const deviceTargets = targets.filter((t) => t.rule_type === 'device');
    const splitTargets = targets.filter((t) => t.rule_type === 'split');
    const totalActiveSplitWeight = splitTargets.filter((t) => t.is_active).reduce((sum, t) => sum + t.weight, 0);

    function submit(event: React.FormEvent) {
        event.preventDefault();
        clearErrors();

        transform((current) => ({
            ...current,
            match_value: current.rule_type === 'device' ? current.match_value : null,
            weight: Number(current.weight) || 50,
            priority: Number(current.priority) || 0,
        }));

        post(`/links/${linkId}/targets`, {
            preserveScroll: true,
            onSuccess: () => reset('label', 'target_url'),
        });
    }

    function handleToggle(target: LinkTargetItem) {
        router.patch(
            `/links/${linkId}/targets/${target.id}`,
            { is_active: !target.is_active },
            { preserveScroll: true },
        );
    }

    function handleDelete(target: LinkTargetItem) {
        if (!window.confirm(`Remove routing target "${target.label}"?`)) {
            return;
        }
        router.delete(`/links/${linkId}/targets/${target.id}`, { preserveScroll: true });
    }

    return (
        <div className="space-y-5 rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
            <div className="flex flex-wrap items-start justify-between gap-3 border-b border-slate-100 pb-4 dark:border-slate-800">
                <div className="flex items-start gap-2.5">
                    <div className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600 dark:bg-indigo-950/70 dark:text-indigo-400">
                        <GitBranch className="size-4" />
                    </div>
                    <div>
                        <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                            Smart Redirect Rules &amp; A/B Split Testing
                        </h2>
                        <p className="text-xs text-slate-500 dark:text-slate-400">
                            Device rules are checked first (by priority). Otherwise active A/B split variants share
                            traffic proportionally, falling back to{' '}
                            <span className="font-mono text-slate-700 dark:text-slate-300">{defaultUrl}</span>.
                        </p>
                    </div>
                </div>
            </div>

            <form
                onSubmit={submit}
                className="space-y-3 rounded-xl border border-slate-200 bg-slate-50/60 p-4 dark:border-slate-800 dark:bg-slate-950/60"
            >
                <div className="grid gap-3 md:grid-cols-4">
                    <div>
                        <label
                            htmlFor="target-rule-type"
                            className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                        >
                            Rule Type
                        </label>
                        <select
                            id="target-rule-type"
                            value={data.rule_type}
                            onChange={(e) => setData('rule_type', e.target.value as 'device' | 'split')}
                            className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                        >
                            <option value="device">Device / OS Targeting</option>
                            <option value="split">A/B Split Variant</option>
                        </select>
                    </div>

                    {data.rule_type === 'device' ? (
                        <div>
                            <label
                                htmlFor="target-match"
                                className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                            >
                                Match Device / OS
                            </label>
                            <select
                                id="target-match"
                                value={data.match_value}
                                onChange={(e) => setData('match_value', e.target.value)}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                            >
                                {deviceOptions.map((opt) => (
                                    <option key={opt.value} value={opt.value}>
                                        {opt.label}
                                    </option>
                                ))}
                            </select>
                            {errors.match_value && (
                                <p className="mt-1 text-[11px] text-rose-600 dark:text-rose-400">
                                    {errors.match_value}
                                </p>
                            )}
                        </div>
                    ) : (
                        <div>
                            <label
                                htmlFor="target-weight"
                                className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                            >
                                Split Weight (e.g. 50)
                            </label>
                            <input
                                id="target-weight"
                                type="number"
                                min={1}
                                max={1000}
                                value={data.weight}
                                onChange={(e) => setData('weight', Number(e.target.value))}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                            />
                            {errors.weight && (
                                <p className="mt-1 text-[11px] text-rose-600 dark:text-rose-400">{errors.weight}</p>
                            )}
                        </div>
                    )}

                    <div>
                        <label
                            htmlFor="target-label"
                            className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                        >
                            Label
                        </label>
                        <input
                            id="target-label"
                            type="text"
                            required
                            placeholder={
                                data.rule_type === 'device' ? 'e.g. iOS App Store' : 'e.g. Variant B (Green CTA)'
                            }
                            value={data.label}
                            onChange={(e) => setData('label', e.target.value)}
                            className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                        />
                        {errors.label && (
                            <p className="mt-1 text-[11px] text-rose-600 dark:text-rose-400">{errors.label}</p>
                        )}
                    </div>

                    {data.rule_type === 'device' ? (
                        <div>
                            <label
                                htmlFor="target-priority"
                                className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                            >
                                Priority (lower runs first)
                            </label>
                            <input
                                id="target-priority"
                                type="number"
                                min={0}
                                max={1000}
                                value={data.priority}
                                onChange={(e) => setData('priority', Number(e.target.value))}
                                className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                            />
                        </div>
                    ) : (
                        <div className="flex items-end text-[11px] text-slate-500 dark:text-slate-400">
                            Same visitor gets a consistent variant via sticky hash.
                        </div>
                    )}
                </div>

                <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
                    <div className="grow">
                        <label
                            htmlFor="target-url"
                            className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                        >
                            Destination URL
                        </label>
                        <input
                            id="target-url"
                            type="url"
                            required
                            placeholder="https://example.com/custom-destination"
                            value={data.target_url}
                            onChange={(e) => setData('target_url', e.target.value)}
                            className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                        />
                        {errors.target_url && (
                            <p className="mt-1 text-[11px] text-rose-600 dark:text-rose-400">{errors.target_url}</p>
                        )}
                    </div>

                    <button
                        type="submit"
                        disabled={processing}
                        className="inline-flex shrink-0 items-center justify-center gap-1.5 rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white transition hover:bg-indigo-700 disabled:opacity-60"
                    >
                        <Plus className="size-3.5" />
                        <span>{processing ? 'Adding...' : 'Add Rule'}</span>
                    </button>
                </div>
            </form>

            {targets.length === 0 ? (
                <p className="py-2 text-xs text-slate-500 dark:text-slate-400">
                    No smart redirect rules or A/B split variants configured yet.
                </p>
            ) : (
                <div className="grid gap-4 lg:grid-cols-2">
                    <div className="space-y-2.5">
                        <div className="flex items-center gap-1.5 text-xs font-semibold text-slate-700 dark:text-slate-300">
                            <Smartphone className="size-3.5 text-sky-600 dark:text-sky-400" />
                            <span>Device / OS Targeting ({deviceTargets.length})</span>
                        </div>
                        {deviceTargets.length === 0 ? (
                            <p className="text-xs text-slate-400">None configured.</p>
                        ) : (
                            <div className="space-y-2">
                                {deviceTargets.map((target) => (
                                    <div
                                        key={target.id}
                                        className="flex items-center justify-between gap-3 rounded-xl border border-slate-200 p-3 text-xs dark:border-slate-800"
                                    >
                                        <div className="min-w-0 space-y-0.5">
                                            <div className="flex flex-wrap items-center gap-1.5">
                                                <span className="font-semibold text-slate-900 dark:text-white">
                                                    {target.label}
                                                </span>
                                                <span className="rounded bg-sky-100 px-1.5 py-0.5 text-[10px] font-semibold text-sky-700 uppercase dark:bg-sky-950/70 dark:text-sky-300">
                                                    {target.match_value}
                                                </span>
                                                <span className="text-[10px] text-slate-400">P{target.priority}</span>
                                                {!target.is_active && (
                                                    <span className="rounded bg-slate-200 px-1.5 py-0.5 text-[10px] font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-400">
                                                        Paused
                                                    </span>
                                                )}
                                            </div>
                                            <p className="truncate text-[11px] text-slate-500 dark:text-slate-400">
                                                {target.target_url}
                                            </p>
                                        </div>

                                        <div className="flex shrink-0 items-center gap-1">
                                            <button
                                                type="button"
                                                onClick={() => handleToggle(target)}
                                                aria-label={
                                                    target.is_active
                                                        ? `Pause ${target.label}`
                                                        : `Enable ${target.label}`
                                                }
                                                className="rounded-lg border border-slate-200 p-1.5 text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                                            >
                                                {target.is_active ? (
                                                    <Pause className="size-3.5" />
                                                ) : (
                                                    <Play className="size-3.5" />
                                                )}
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => handleDelete(target)}
                                                aria-label={`Delete ${target.label}`}
                                                className="rounded-lg border border-rose-200 p-1.5 text-rose-600 hover:bg-rose-50 dark:border-rose-900/60 dark:text-rose-400 dark:hover:bg-rose-950/60"
                                            >
                                                <Trash2 className="size-3.5" />
                                            </button>
                                        </div>
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>

                    <div className="space-y-2.5">
                        <div className="flex items-center gap-1.5 text-xs font-semibold text-slate-700 dark:text-slate-300">
                            <Split className="size-3.5 text-violet-600 dark:text-violet-400" />
                            <span>A/B Split Variants ({splitTargets.length})</span>
                        </div>
                        {splitTargets.length === 0 ? (
                            <p className="text-xs text-slate-400">None configured.</p>
                        ) : (
                            <div className="space-y-2">
                                {splitTargets.map((target) => {
                                    const share =
                                        target.is_active && totalActiveSplitWeight > 0
                                            ? Math.round((target.weight / totalActiveSplitWeight) * 100)
                                            : 0;
                                    return (
                                        <div
                                            key={target.id}
                                            className="flex items-center justify-between gap-3 rounded-xl border border-slate-200 p-3 text-xs dark:border-slate-800"
                                        >
                                            <div className="min-w-0 space-y-0.5">
                                                <div className="flex flex-wrap items-center gap-1.5">
                                                    <span className="font-semibold text-slate-900 dark:text-white">
                                                        {target.label}
                                                    </span>
                                                    <span className="rounded bg-violet-100 px-1.5 py-0.5 text-[10px] font-semibold text-violet-700 dark:bg-violet-950/70 dark:text-violet-300">
                                                        Weight {target.weight} ({share}%)
                                                    </span>
                                                    {!target.is_active && (
                                                        <span className="rounded bg-slate-200 px-1.5 py-0.5 text-[10px] font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-400">
                                                            Paused
                                                        </span>
                                                    )}
                                                </div>
                                                <p className="truncate text-[11px] text-slate-500 dark:text-slate-400">
                                                    {target.target_url}
                                                </p>
                                            </div>

                                            <div className="flex shrink-0 items-center gap-1">
                                                <button
                                                    type="button"
                                                    onClick={() => handleToggle(target)}
                                                    aria-label={
                                                        target.is_active
                                                            ? `Pause ${target.label}`
                                                            : `Enable ${target.label}`
                                                    }
                                                    className="rounded-lg border border-slate-200 p-1.5 text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                                                >
                                                    {target.is_active ? (
                                                        <Pause className="size-3.5" />
                                                    ) : (
                                                        <Play className="size-3.5" />
                                                    )}
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => handleDelete(target)}
                                                    aria-label={`Delete ${target.label}`}
                                                    className="rounded-lg border border-rose-200 p-1.5 text-rose-600 hover:bg-rose-50 dark:border-rose-900/60 dark:text-rose-400 dark:hover:bg-rose-950/60"
                                                >
                                                    <Trash2 className="size-3.5" />
                                                </button>
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        )}
                    </div>
                </div>
            )}
        </div>
    );
}
