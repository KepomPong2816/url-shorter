import { Form, Head, Link } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import GuestLayout from '../../layouts/GuestLayout';

export default function Register() {
    return (
        <GuestLayout>
            <Head title="Create Account" />

            <div className="mx-auto flex max-w-md flex-col justify-center px-4 py-16">
                <div className="animate-slide-up rounded-2xl border border-slate-200 bg-white p-6 shadow-sm sm:p-8 dark:border-slate-800 dark:bg-slate-900">
                    <h1 className="text-xl font-bold text-slate-900 dark:text-white">Create a New Account</h1>
                    <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
                        We&apos;ll send an activation link to your email, and any links created in this session will be
                        saved to your account.
                    </p>

                    <Form action="/register" method="post" className="mt-6 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label
                                        htmlFor="name"
                                        className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                                    >
                                        Full Name
                                    </label>
                                    <input
                                        id="name"
                                        name="name"
                                        type="text"
                                        required
                                        autoComplete="name"
                                        placeholder="Jane Doe"
                                        className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                    />
                                    {errors.name && (
                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.name}</p>
                                    )}
                                </div>

                                <div>
                                    <label
                                        htmlFor="email"
                                        className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                                    >
                                        Email Address
                                    </label>
                                    <input
                                        id="email"
                                        name="email"
                                        type="email"
                                        required
                                        autoComplete="email"
                                        placeholder="you@example.com"
                                        className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                    />
                                    {errors.email && (
                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.email}</p>
                                    )}
                                </div>

                                <div>
                                    <label
                                        htmlFor="password"
                                        className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                                    >
                                        Password
                                    </label>
                                    <input
                                        id="password"
                                        name="password"
                                        type="password"
                                        required
                                        autoComplete="new-password"
                                        placeholder="Minimum 8 characters"
                                        className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                    />
                                    {errors.password && (
                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">
                                            {errors.password}
                                        </p>
                                    )}
                                </div>

                                <div>
                                    <label
                                        htmlFor="password_confirmation"
                                        className="block text-sm font-medium text-slate-700 dark:text-slate-300"
                                    >
                                        Confirm Password
                                    </label>
                                    <input
                                        id="password_confirmation"
                                        name="password_confirmation"
                                        type="password"
                                        required
                                        autoComplete="new-password"
                                        className="mt-1.5 w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                    />
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="inline-flex w-full items-center justify-center gap-2 rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-semibold text-white shadow-xs transition hover:bg-indigo-700 active:scale-[0.98] disabled:opacity-60"
                                >
                                    {processing && <Loader2 className="size-4 animate-spin" />}
                                    <span>{processing ? 'Creating account...' : 'Create Account'}</span>
                                </button>
                            </>
                        )}
                    </Form>

                    <p className="mt-5 text-center text-sm text-slate-500 dark:text-slate-400">
                        Already have an account?{' '}
                        <Link
                            href="/login"
                            className="font-semibold text-indigo-600 hover:underline dark:text-indigo-400"
                        >
                            Sign in here
                        </Link>
                    </p>
                </div>
            </div>
        </GuestLayout>
    );
}
