import { Form, Head } from '@inertiajs/react';
import { Loader2, Lock } from 'lucide-react';
import GuestLayout from '../../layouts/GuestLayout';

interface Props {
    slug: string;
    title: string | null;
}

export default function Unlock({ slug, title }: Props) {
    return (
        <GuestLayout>
            <Head title={`Unlock /${slug}`} />

            <div className="mx-auto flex max-w-md flex-col justify-center px-4 py-16">
                <div className="animate-slide-up rounded-2xl border border-slate-200 bg-white p-6 text-center shadow-sm sm:p-8 dark:border-slate-800 dark:bg-slate-900">
                    <div className="mx-auto flex size-12 items-center justify-center rounded-2xl bg-indigo-50 text-indigo-600 dark:bg-indigo-950/70 dark:text-indigo-400">
                        <Lock className="size-6" />
                    </div>
                    <h1 className="mt-4 text-xl font-bold text-slate-900 dark:text-white">Password-Protected Link</h1>
                    <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
                        Enter the password to access{' '}
                        <span className="font-semibold text-slate-700 dark:text-slate-200">/{slug}</span>
                        {title ? ` (${title})` : ''}.
                    </p>

                    <Form action={`/unlock/${slug}`} method="post" className="mt-6 space-y-4 text-left">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label
                                        htmlFor="password"
                                        className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                                    >
                                        Link Password
                                    </label>
                                    <input
                                        id="password"
                                        name="password"
                                        type="password"
                                        required
                                        autoFocus
                                        className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                    />
                                    {errors.password && (
                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">
                                            {errors.password}
                                        </p>
                                    )}
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="inline-flex w-full items-center justify-center gap-2 rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-semibold text-white shadow-xs transition hover:bg-indigo-700 active:scale-[0.98] disabled:opacity-60"
                                >
                                    {processing && <Loader2 className="size-4 animate-spin" />}
                                    <span>{processing ? 'Verifying...' : 'Unlock Link'}</span>
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </div>
        </GuestLayout>
    );
}
