import { usePage } from '@inertiajs/react';
import { AlertCircle, CheckCircle2, X } from 'lucide-react';
import { useEffect, useState } from 'react';
import type { SharedProps } from '../types';

export default function FlashToast() {
    const page = usePage<SharedProps>();
    const rawError = typeof page.flash?.error === 'string' ? page.flash.error : null;
    const rawToast = typeof page.flash?.toast === 'string' ? page.flash.toast : null;
    const rawStatus = typeof page.props.status === 'string' ? page.props.status : null;

    const message = rawError ?? rawToast ?? rawStatus;
    const isError = rawError !== null;
    const [visible, setVisible] = useState(false);

    useEffect(() => {
        if (!message) {
            setVisible(false);
            return;
        }
        setVisible(true);
        const timer = window.setTimeout(() => {
            setVisible(false);
        }, 4500);

        return () => window.clearTimeout(timer);
    }, [message, isError, page.props, page.flash]);

    if (!message || !visible) {
        return null;
    }

    return (
        <div
            role={isError ? 'alert' : 'status'}
            className={`fixed right-4 bottom-4 z-50 flex max-w-md items-center gap-3 rounded-xl border bg-white px-4 py-3 text-sm font-medium text-slate-800 shadow-lg dark:bg-slate-900 dark:text-slate-100 ${
                isError ? 'border-rose-200 dark:border-rose-800/70' : 'border-emerald-200 dark:border-emerald-800/70'
            }`}
        >
            {isError ? (
                <AlertCircle className="size-5 shrink-0 text-rose-600 dark:text-rose-400" />
            ) : (
                <CheckCircle2 className="size-5 shrink-0 text-emerald-600 dark:text-emerald-400" />
            )}
            <span className="grow">{message}</span>
            <button
                type="button"
                onClick={() => setVisible(false)}
                aria-label="Dismiss notification"
                className="rounded-lg p-1 text-slate-400 transition hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-200"
            >
                <X className="size-4" />
            </button>
        </div>
    );
}
