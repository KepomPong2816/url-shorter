import { Link, usePage } from '@inertiajs/react';
import { LayoutDashboard, Link2, MailCheck } from 'lucide-react';
import type { ReactNode } from 'react';
import FlashToast from '../components/FlashToast';
import ThemeToggle from '../components/ThemeToggle';
import type { SharedProps } from '../types';

export default function GuestLayout({ children }: { children: ReactNode }) {
    const { props } = usePage<SharedProps>();
    const user = props.auth?.user;

    return (
        <div className="flex min-h-screen flex-col bg-slate-50 text-slate-900 transition-colors duration-200 dark:bg-slate-950 dark:text-slate-100">
            <header className="sticky top-0 z-30 border-b border-slate-200/80 bg-white/85 backdrop-blur-md dark:border-slate-800/80 dark:bg-slate-900/85">
                <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3.5 sm:px-6">
                    <Link href="/" className="group flex items-center gap-2.5 text-slate-900 dark:text-white">
                        <span className="flex size-9 items-center justify-center rounded-xl bg-indigo-600 text-white shadow-xs transition group-hover:scale-105 group-hover:bg-indigo-700">
                            <Link2 className="size-5" />
                        </span>
                        <span className="text-lg font-bold tracking-tight">{props.name || 'Shortify'}</span>
                    </Link>

                    <nav className="flex items-center gap-2.5 text-sm font-medium">
                        <ThemeToggle />
                        {user ? (
                            user.email_verified_at ? (
                                <Link
                                    href="/dashboard"
                                    className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 px-4 py-2 text-white shadow-xs transition hover:bg-indigo-700 active:scale-[0.98]"
                                >
                                    <LayoutDashboard className="size-4" />
                                    <span>Dashboard</span>
                                </Link>
                            ) : (
                                <Link
                                    href="/email/verify"
                                    className="inline-flex items-center gap-2 rounded-xl bg-amber-600 px-4 py-2 text-white shadow-xs transition hover:bg-amber-700 active:scale-[0.98]"
                                >
                                    <MailCheck className="size-4" />
                                    <span>Verify Email</span>
                                </Link>
                            )
                        ) : (
                            <>
                                <Link
                                    href="/login"
                                    className="rounded-xl px-3.5 py-2 text-slate-700 transition hover:bg-slate-100 active:scale-[0.98] dark:text-slate-200 dark:hover:bg-slate-800"
                                >
                                    Sign In
                                </Link>
                                <Link
                                    href="/register"
                                    className="rounded-xl bg-slate-900 px-4 py-2 text-white shadow-xs transition hover:bg-slate-800 active:scale-[0.98] dark:bg-indigo-600 dark:hover:bg-indigo-500"
                                >
                                    Sign Up Free
                                </Link>
                            </>
                        )}
                    </nav>
                </div>
            </header>

            <main className="grow">{children}</main>

            <FlashToast />
        </div>
    );
}
