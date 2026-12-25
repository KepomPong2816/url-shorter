import { usePage } from '@inertiajs/react';
import { AlertCircle, CheckCircle2, Info, X } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import type { SharedProps } from '../types';

type ToastVariant = 'success' | 'error' | 'info';

interface ActiveToast {
    id: number;
    variant: ToastVariant;
    message: string;
}

const variantStyles: Record<ToastVariant, { container: string; icon: string }> = {
    success: {
        container: 'border-emerald-200 dark:border-emerald-800/70',
        icon: 'text-emerald-600 dark:text-emerald-400',
    },
    error: {
        container: 'border-rose-200 dark:border-rose-800/70',
        icon: 'text-rose-600 dark:text-rose-400',
    },
    info: {
        container: 'border-indigo-200 dark:border-indigo-800/70',
        icon: 'text-indigo-600 dark:text-indigo-400',
    },
};

export default function FlashToast() {
    const page = usePage<SharedProps>();
    const [activeToast, setActiveToast] = useState<ActiveToast | null>(null);
    const seqRef = useRef(0);

    useEffect(() => {
        const errorMsg = typeof page.flash?.error === 'string' ? page.flash.error : null;
        const toastMsg = typeof page.flash?.toast === 'string' ? page.flash.toast : null;
        const statusMsg = typeof page.props.status === 'string' ? page.props.status : null;

        let next: { variant: ToastVariant; message: string } | null = null;
        if (errorMsg) {
            next = { variant: 'error', message: errorMsg };
        } else if (toastMsg) {
            next = { variant: 'success', message: toastMsg };
        } else if (statusMsg) {
            next = { variant: 'info', message: statusMsg };
        }

        if (!next) {
            return;
        }

        seqRef.current += 1;
        const id = seqRef.current;
        setActiveToast({ id, variant: next.variant, message: next.message });

        const timer = window.setTimeout(() => {
            setActiveToast((current) => (current?.id === id ? null : current));
        }, 4500);

        return () => window.clearTimeout(timer);
    }, [page.flash, page.props.status]);

    if (!activeToast) {
        return null;
    }

    const styles = variantStyles[activeToast.variant];
    const Icon = activeToast.variant === 'error' ? AlertCircle : activeToast.variant === 'info' ? Info : CheckCircle2;

    return (
        <div
            key={activeToast.id}
            role={activeToast.variant === 'error' ? 'alert' : 'status'}
            className={`animate-toast-in fixed right-4 bottom-4 z-50 flex max-w-md items-center gap-3 rounded-xl border bg-white px-4 py-3 text-sm font-medium text-slate-800 shadow-lg dark:bg-slate-900 dark:text-slate-100 ${styles.container}`}
        >
            <Icon className={`size-5 shrink-0 ${styles.icon}`} />
            <span className="grow">{activeToast.message}</span>
            <button
                type="button"
                onClick={() => setActiveToast(null)}
                aria-label="Dismiss notification"
                className="rounded-lg p-1 text-slate-400 transition hover:bg-slate-100 hover:text-slate-600 active:scale-95 dark:hover:bg-slate-800 dark:hover:text-slate-200"
            >
                <X className="size-4" />
            </button>
        </div>
    );
}
