import type { ClickTimelinePoint } from '../types';

export function ClickTimelineChart({
    points,
    emptyMessage = 'No click activity recorded in this period.',
}: {
    points: ClickTimelinePoint[];
    emptyMessage?: string;
}) {
    if (points.length === 0) {
        return <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">{emptyMessage}</p>;
    }

    const maxClicks = Math.max(1, ...points.map((p) => p.clicks));

    return (
        <div className="mt-4 space-y-3">
            <div className="flex items-center gap-4 text-xs text-slate-500 dark:text-slate-400">
                <span className="inline-flex items-center gap-1.5">
                    <span className="size-2.5 rounded-xs bg-indigo-600 dark:bg-indigo-500" />
                    Total Clicks
                </span>
                <span className="inline-flex items-center gap-1.5">
                    <span className="size-2.5 rounded-xs bg-emerald-500 dark:bg-emerald-400" />
                    Unique Visitors
                </span>
            </div>

            <div className="flex h-44 items-end gap-2 overflow-x-auto pt-4">
                {points.map((point) => {
                    const totalHeight =
                        point.clicks > 0 ? Math.max(8, Math.round((point.clicks / maxClicks) * 100)) : 4;
                    const uniqueHeight =
                        point.unique_visitors > 0
                            ? Math.max(6, Math.round((point.unique_visitors / maxClicks) * 100))
                            : 0;
                    const shortLabel = point.bucket.length > 10 ? point.bucket.slice(11, 16) : point.bucket.slice(5);

                    return (
                        <div
                            key={point.bucket}
                            title={`${point.bucket}: ${point.clicks} clicks (${point.unique_visitors} unique)`}
                            className="flex min-w-8 flex-1 flex-col items-center gap-1.5"
                        >
                            <span className="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
                                {point.clicks}
                            </span>
                            <div className="flex h-28 w-full items-end justify-center gap-1 rounded-md bg-slate-100/70 px-1 py-1 dark:bg-slate-800/60">
                                <div
                                    className="w-2.5 rounded-t-sm bg-indigo-600 transition-all dark:bg-indigo-500"
                                    style={{ height: `${totalHeight}%` }}
                                />
                                {uniqueHeight > 0 && (
                                    <div
                                        className="w-2.5 rounded-t-sm bg-emerald-500 transition-all dark:bg-emerald-400"
                                        style={{ height: `${uniqueHeight}%` }}
                                    />
                                )}
                            </div>
                            <span className="text-[10px] whitespace-nowrap text-slate-500 dark:text-slate-400">
                                {shortLabel}
                            </span>
                        </div>
                    );
                })}
            </div>
        </div>
    );
}

export interface BreakdownBarItem {
    label: string;
    clicks: number;
}

export function BreakdownBars({
    items,
    emptyMessage = 'No data available.',
    barClass = 'bg-indigo-600 dark:bg-indigo-500',
}: {
    items: BreakdownBarItem[];
    emptyMessage?: string;
    barClass?: string;
}) {
    if (items.length === 0) {
        return <p className="mt-4 text-sm text-slate-500 dark:text-slate-400">{emptyMessage}</p>;
    }

    const total = Math.max(
        1,
        items.reduce((acc, item) => acc + item.clicks, 0),
    );

    return (
        <div className="mt-4 space-y-3">
            {items.map((item) => {
                const pct = Math.round((item.clicks / total) * 100);
                return (
                    <div key={item.label} className="space-y-1">
                        <div className="flex items-center justify-between gap-2 text-xs">
                            <span className="truncate font-medium capitalize text-slate-700 dark:text-slate-200">
                                {item.label}
                            </span>
                            <span className="shrink-0 font-semibold text-slate-600 dark:text-slate-400">
                                {item.clicks} ({pct}%)
                            </span>
                        </div>
                        <div className="h-2 overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                            <div
                                className={`h-full rounded-full ${barClass}`}
                                style={{ width: `${Math.max(4, pct)}%` }}
                            />
                        </div>
                    </div>
                );
            })}
        </div>
    );
}
