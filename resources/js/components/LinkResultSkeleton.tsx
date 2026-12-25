import { Loader2 } from 'lucide-react';

export default function LinkResultSkeleton() {
    return (
        <div
            role="status"
            aria-live="polite"
            aria-label="Generating short link and QR code"
            className="animate-slide-up relative overflow-hidden rounded-2xl border border-indigo-200/80 bg-white p-5 shadow-md ring-1 ring-indigo-100/80 dark:border-indigo-900/60 dark:bg-slate-900 dark:ring-indigo-950/60"
        >
            <div className="pointer-events-none absolute inset-x-0 top-0 h-1 overflow-hidden bg-indigo-100/70 dark:bg-indigo-950">
                <div className="animate-progress-indeterminate h-full rounded-full" />
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-4 dark:border-slate-800">
                <div>
                    <span className="inline-flex items-center gap-1.5 rounded-full bg-indigo-50 px-2.5 py-1 text-xs font-semibold text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300">
                        <Loader2 className="size-3.5 animate-spin" />
                        Generating short link &amp; QR code...
                    </span>
                    <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                        Validating URL, reserving slug, and preparing instant QR...
                    </p>
                </div>

                <div className="inline-flex gap-1 rounded-xl border border-slate-200 bg-slate-50 p-1 dark:border-slate-700 dark:bg-slate-950">
                    <div className="skeleton-shimmer h-7 w-14 rounded-lg" />
                    <div className="skeleton-shimmer h-7 w-20 rounded-lg" />
                    <div className="skeleton-shimmer h-7 w-18 rounded-lg" />
                </div>
            </div>

            <div className="mt-4 grid gap-5 md:grid-cols-[1fr_auto]">
                <div className="flex flex-col justify-between gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950">
                    <div>
                        <div className="skeleton-shimmer h-3 w-28 rounded" />
                        <div className="mt-2.5 flex items-center justify-between gap-3 rounded-xl border border-slate-200 bg-white px-3.5 py-3 dark:border-slate-800 dark:bg-slate-900">
                            <div className="skeleton-shimmer h-5 w-2/3 rounded-md" />
                            <div className="skeleton-shimmer h-8 w-24 shrink-0 rounded-lg" />
                        </div>
                    </div>

                    <div className="space-y-2">
                        <div className="skeleton-shimmer h-3 w-4/5 rounded" />
                        <div className="skeleton-shimmer h-3 w-1/3 rounded" />
                    </div>
                </div>

                <div className="flex flex-col items-center justify-between gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950">
                    <div className="skeleton-shimmer h-3 w-24 rounded" />
                    <div className="skeleton-shimmer size-36 rounded-xl border border-slate-200/70 dark:border-slate-800" />
                    <div className="flex w-full items-center justify-center gap-2">
                        <div className="skeleton-shimmer h-7 w-16 rounded-lg" />
                        <div className="skeleton-shimmer h-7 w-16 rounded-lg" />
                    </div>
                </div>
            </div>
        </div>
    );
}
