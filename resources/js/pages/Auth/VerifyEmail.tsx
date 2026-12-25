import { Form, Head, Link, usePage } from '@inertiajs/react';
import { AlertCircle, CheckCircle2, Loader2, LogOut, MailCheck, Send } from 'lucide-react';
import GuestLayout from '../../layouts/GuestLayout';
import type { SharedProps } from '../../types';

interface VerifyEmailProps {
    email: string;
}

export default function VerifyEmail({ email }: VerifyEmailProps) {
    const page = usePage<SharedProps>();
    const status = typeof page.flash?.status === 'string' ? page.flash.status : null;
    const error = typeof page.flash?.error === 'string' ? page.flash.error : null;

    return (
        <GuestLayout>
            <Head title="Verify Email" />

            <div className="mx-auto flex max-w-md flex-col justify-center px-4 py-16">
                <div className="animate-slide-up rounded-2xl border border-slate-200 bg-white p-6 shadow-sm sm:p-8 dark:border-slate-800 dark:bg-slate-900">
                    <div className="mb-4 flex size-12 items-center justify-center rounded-2xl bg-indigo-50 text-indigo-600 dark:bg-indigo-950/60 dark:text-indigo-400">
                        <MailCheck className="size-6" />
                    </div>

                    <h1 className="text-xl font-bold text-slate-900 dark:text-white">Verify Your Email Address</h1>
                    <p className="mt-2 text-sm leading-relaxed text-slate-600 dark:text-slate-400">
                        We&apos;ve sent an activation link to{' '}
                        <span className="font-semibold text-slate-900 dark:text-slate-100">{email}</span>. Click the
                        link in that email to activate your account and access your dashboard.
                    </p>

                    {status && (
                        <div className="mt-5 flex items-start gap-2.5 rounded-xl border border-emerald-200 bg-emerald-50 p-3.5 text-sm text-emerald-800 dark:border-emerald-800/70 dark:bg-emerald-950/40 dark:text-emerald-200">
                            <CheckCircle2 className="mt-0.5 size-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
                            <span>{status}</span>
                        </div>
                    )}

                    {error && (
                        <div className="mt-5 flex items-start gap-2.5 rounded-xl border border-rose-200 bg-rose-50 p-3.5 text-sm text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/40 dark:text-rose-200">
                            <AlertCircle className="mt-0.5 size-4 shrink-0 text-rose-600 dark:text-rose-400" />
                            <span>{error}</span>
                        </div>
                    )}

                    <div className="mt-6 space-y-3">
                        <Form action="/email/verification-notification" method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="inline-flex w-full items-center justify-center gap-2 rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-semibold text-white shadow-xs transition hover:bg-indigo-700 active:scale-[0.98] disabled:opacity-60"
                                >
                                    {processing ? (
                                        <Loader2 className="size-4 animate-spin" />
                                    ) : (
                                        <Send className="size-4" />
                                    )}
                                    <span>
                                        {processing ? 'Sending verification email...' : 'Resend Verification Email'}
                                    </span>
                                </button>
                            )}
                        </Form>

                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="inline-flex w-full items-center justify-center gap-2 rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm font-medium text-slate-700 transition hover:bg-slate-50 active:scale-[0.98] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                        >
                            <LogOut className="size-4" />
                            <span>Sign Out</span>
                        </Link>
                    </div>

                    <p className="mt-5 text-center text-xs text-slate-500 dark:text-slate-400">
                        The link expires in 60 minutes. If you don&apos;t see the email, please check your spam folder.
                    </p>
                </div>
            </div>
        </GuestLayout>
    );
}
