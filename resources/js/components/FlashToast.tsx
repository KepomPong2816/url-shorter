import { usePage } from '@inertiajs/react';
import { CheckCircle2, X } from 'lucide-react';
import { useEffect, useState } from 'react';

export default function FlashToast() {
    const page = usePage();
    const toast = page.flash?.toast;
    const message = typeof toast === 'string' ? toast : null;
    const [dismissedMessage, setDismissedMessage] = useState<string | null>(null);

    useEffect(() => {
        if (!message) {
            return;
        }
        setDismissedMessage(null);
        const timer = window.setTimeout(() => {
            setDismissedMessage(message);
        }, 4500);

        return () => window.clearTimeout(timer);
    }, [message]);

    if (!message || dismissedMessage === message) {
        return null;
    }

    return (
        <div
            role="status"
            className="fixed right-4 bottom-4 z-50 flex max-w-md items-center gap-3 rounded-xl border border-emerald-200 bg-white px-4 py-3 text-sm font-medium text-slate-800 shadow-lg dark:border-emerald-800/70 dark:bg-slate-900 dark:text-slate-100"
        >
            <CheckCircle2 className="size-5 shrink-0 text-emerald-600 dark:text-emerald-400" />
            <span className="grow">{message}</span>
            <button
                type="button"
                onClick={() => setDismissedMessage(message)}
                aria-label="Dismiss notification"
                className="rounded-lg p-1 text-slate-400 transition hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-200"
            >
                <X className="size-4" />
            </button>
        </div>
    );
}
