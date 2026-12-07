import { Head, Link } from '@inertiajs/react';
import { Ban } from 'lucide-react';
import GuestLayout from '../../layouts/GuestLayout';

interface Props {
    slug: string;
    reason?: string;
}

export default function Inactive({ slug, reason }: Props) {
    const isLimitReached = reason === 'limit_reached';

    return (
        <GuestLayout>
            <Head title={isLimitReached ? 'Click Limit Reached' : 'Link Disabled'} />
            <div className="mx-auto flex max-w-md flex-col justify-center px-4 py-20 text-center">
                <div className="rounded-2xl border border-slate-200 bg-white p-8 shadow-sm dark:border-slate-800 dark:bg-slate-900">
                    <div
                        className={`mx-auto flex size-12 items-center justify-center rounded-2xl ${
                            isLimitReached
                                ? 'bg-rose-100 text-rose-600 dark:bg-rose-950/60 dark:text-rose-400'
                                : 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300'
                        }`}
                    >
                        <Ban className="size-6" />
                    </div>
                    <h1 className="mt-4 text-xl font-bold text-slate-900 dark:text-white">
                        {isLimitReached ? 'Click Limit Reached' : 'Link Disabled'}
                    </h1>
                    <p className="mt-2 text-sm text-slate-600 dark:text-slate-400">
                        {isLimitReached ? (
                            <>
                                The link{' '}
                                <span className="font-semibold text-slate-800 dark:text-slate-200">/{slug}</span> has
                                reached its maximum click limit and is no longer redirecting.
                            </>
                        ) : (
                            <>
                                The link{' '}
                                <span className="font-semibold text-slate-800 dark:text-slate-200">/{slug}</span> has
                                been disabled by its owner and is currently unavailable.
                            </>
                        )}
                    </p>
                    <Link
                        href="/"
                        className="mt-6 inline-flex items-center justify-center rounded-xl bg-indigo-600 px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-indigo-700"
                    >
                        Back to Home
                    </Link>
                </div>
            </div>
        </GuestLayout>
    );
}
