import { Link, usePage } from '@inertiajs/react';
import { ArrowLeft, Link2, PlusCircle, ShieldAlert, Unlink } from 'lucide-react';
import ThemeToggle from '../components/ThemeToggle';
import type { SharedProps } from '../types';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

function getErrorCopy(status: number, fallbackMessage: string) {
    switch (status) {
        case 404:
            return {
                badge: 'Link Unavailable',
                title: 'Link Not Found or Expired',
                description:
                    "This short link doesn't exist, may have reached its expiration date, or is no longer available.",
            };
        case 403:
            return {
                badge: 'Access Restricted',
                title: 'You Do Not Have Permission',
                description: fallbackMessage || 'You are not authorized to access this resource.',
            };
        case 429:
            return {
                badge: 'Rate Limited',
                title: 'Too Many Requests',
                description: 'You have sent too many requests in a short time. Please wait a moment and try again.',
            };
        default:
            return {
                badge: `Error ${status}`,
                title: 'Something Went Wrong',
                description: fallbackMessage || 'An unexpected error occurred while processing your request.',
            };
    }
}

export default function Error({ error }: Props) {
    const { props } = usePage<SharedProps>();
    const copy = getErrorCopy(error.status, error.message);
    const isNotFound = error.status === 404;

    return (
        <div className="relative flex h-dvh w-full flex-col justify-between overflow-hidden bg-slate-50 text-slate-900 transition-colors duration-200 dark:bg-slate-950 dark:text-slate-100">
            {/* Ambient decorative backdrop */}
            <div aria-hidden className="pointer-events-none absolute inset-0 overflow-hidden">
                <div className="absolute -top-28 -left-24 size-80 rounded-full bg-indigo-400/20 blur-3xl dark:bg-indigo-600/20" />
                <div className="absolute -right-24 -bottom-28 size-96 rounded-full bg-violet-400/20 blur-3xl dark:bg-fuchsia-600/15" />
                <div
                    className="absolute inset-0 opacity-[0.35] dark:opacity-[0.18]"
                    style={{
                        backgroundImage:
                            'radial-gradient(circle at 1px 1px, rgb(148 163 184 / 0.35) 1px, transparent 0)',
                        backgroundSize: '28px 28px',
                    }}
                />
            </div>

            {/* Compact top bar */}
            <header className="relative z-10 mx-auto flex w-full max-w-6xl items-center justify-between px-4 py-4 sm:px-6">
                <Link href="/" className="flex items-center gap-2.5 text-slate-900 dark:text-white">
                    <span className="flex size-9 items-center justify-center rounded-xl bg-indigo-600 text-white shadow-sm shadow-indigo-500/30">
                        <Link2 className="size-5" />
                    </span>
                    <span className="text-lg font-bold tracking-tight">{props.name || 'Shortify'}</span>
                </Link>

                <ThemeToggle />
            </header>

            {/* Centered card guaranteed to fit inside viewport */}
            <main className="relative z-10 mx-auto flex w-full max-w-xl grow items-center justify-center px-4">
                <div className="w-full rounded-3xl border border-slate-200/80 bg-white/85 p-6 text-center shadow-2xl shadow-slate-200/60 backdrop-blur-xl sm:p-9 dark:border-slate-800/90 dark:bg-slate-900/80 dark:shadow-black/40">
                    <div className="mx-auto flex size-16 items-center justify-center rounded-2xl border border-indigo-200/70 bg-gradient-to-br from-indigo-50 to-violet-100 text-indigo-600 shadow-inner dark:border-indigo-500/30 dark:from-indigo-950/80 dark:to-violet-950/60 dark:text-indigo-400">
                        {isNotFound ? <Unlink className="size-8" /> : <ShieldAlert className="size-8" />}
                    </div>

                    <div className="mt-4 inline-flex items-center gap-1.5 rounded-full border border-indigo-200/80 bg-indigo-50/80 px-3 py-1 text-xs font-semibold text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-950/60 dark:text-indigo-300">
                        <span className="size-1.5 rounded-full bg-indigo-500" />
                        <span>{copy.badge}</span>
                    </div>

                    <p className="mt-3 bg-gradient-to-r from-indigo-600 via-violet-600 to-fuchsia-600 bg-clip-text text-6xl font-black tracking-tight text-transparent sm:text-7xl dark:from-indigo-400 dark:via-violet-400 dark:to-fuchsia-400">
                        {error.status}
                    </p>

                    <h1 className="mt-2 text-xl font-bold tracking-tight text-slate-900 sm:text-2xl dark:text-white">
                        {copy.title}
                    </h1>

                    <p className="mx-auto mt-2.5 max-w-md text-sm leading-relaxed text-slate-600 dark:text-slate-400">
                        {copy.description}
                    </p>

                    <div className="mt-6 flex flex-col items-center justify-center gap-3 sm:flex-row">
                        <Link
                            href="/"
                            className="inline-flex w-full items-center justify-center gap-2 rounded-xl bg-indigo-600 px-5 py-2.5 text-sm font-semibold text-white shadow-md shadow-indigo-600/20 transition hover:bg-indigo-700 sm:w-auto"
                        >
                            <PlusCircle className="size-4" />
                            <span>Create a New Short Link</span>
                        </Link>

                        <button
                            type="button"
                            onClick={() => window.history.back()}
                            className="inline-flex w-full items-center justify-center gap-2 rounded-xl border border-slate-200 bg-white px-5 py-2.5 text-sm font-semibold text-slate-700 transition hover:bg-slate-50 sm:w-auto dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                        >
                            <ArrowLeft className="size-4" />
                            <span>Go Back</span>
                        </button>
                    </div>
                </div>
            </main>

            <div aria-hidden className="h-4" />
        </div>
    );
}
