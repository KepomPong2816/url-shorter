import { Link } from '@inertiajs/react';

interface PaginationProps {
    currentPage: number;
    lastPage: number;
    prevPageUrl: string | null;
    nextPageUrl: string | null;
    total: number;
}

export default function Pagination({ currentPage, lastPage, prevPageUrl, nextPageUrl, total }: PaginationProps) {
    if (lastPage <= 1) {
        return null;
    }

    return (
        <div className="flex flex-wrap items-center justify-between gap-3 border-t border-slate-200 px-4 py-3 text-sm dark:border-slate-800">
            <p className="text-slate-500 dark:text-slate-400">
                Page <span className="font-medium text-slate-900 dark:text-white">{currentPage}</span> of{' '}
                <span className="font-medium text-slate-900 dark:text-white">{lastPage}</span> ({total} links)
            </p>
            <div className="flex items-center gap-2">
                {prevPageUrl ? (
                    <Link
                        href={prevPageUrl}
                        preserveScroll
                        className="rounded-lg border border-slate-200 bg-white px-3 py-1.5 font-medium text-slate-700 transition hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                    >
                        Previous
                    </Link>
                ) : (
                    <span className="rounded-lg border border-slate-100 bg-slate-50 px-3 py-1.5 text-slate-400 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-600">
                        Previous
                    </span>
                )}

                {nextPageUrl ? (
                    <Link
                        href={nextPageUrl}
                        preserveScroll
                        className="rounded-lg border border-slate-200 bg-white px-3 py-1.5 font-medium text-slate-700 transition hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                    >
                        Next
                    </Link>
                ) : (
                    <span className="rounded-lg border border-slate-100 bg-slate-50 px-3 py-1.5 text-slate-400 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-600">
                        Next
                    </span>
                )}
            </div>
        </div>
    );
}
