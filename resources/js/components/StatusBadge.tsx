import { Lock } from 'lucide-react';

interface StatusBadgeProps {
    isActive: boolean;
    isExpired: boolean;
    isClickLimitReached?: boolean;
    hasPassword?: boolean;
}

export default function StatusBadge({
    isActive,
    isExpired,
    isClickLimitReached = false,
    hasPassword = false,
}: StatusBadgeProps) {
    return (
        <div className="flex flex-wrap items-center gap-1.5">
            {isExpired ? (
                <span className="inline-flex items-center rounded-full bg-amber-100 px-2.5 py-0.5 text-xs font-medium text-amber-800 dark:bg-amber-950/70 dark:text-amber-300">
                    Expired
                </span>
            ) : isClickLimitReached ? (
                <span className="inline-flex items-center rounded-full bg-rose-100 px-2.5 py-0.5 text-xs font-medium text-rose-800 dark:bg-rose-950/70 dark:text-rose-300">
                    Limit Reached
                </span>
            ) : isActive ? (
                <span className="inline-flex items-center rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-medium text-emerald-800 dark:bg-emerald-950/70 dark:text-emerald-300">
                    Active
                </span>
            ) : (
                <span className="inline-flex items-center rounded-full bg-slate-200 px-2.5 py-0.5 text-xs font-medium text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                    Inactive
                </span>
            )}

            {hasPassword && (
                <span className="inline-flex items-center gap-1 rounded-full bg-indigo-50 px-2.5 py-0.5 text-xs font-medium text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300">
                    <Lock className="size-3" />
                    Password
                </span>
            )}
        </div>
    );
}
