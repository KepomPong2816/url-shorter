import { Link, usePage } from '@inertiajs/react';
import { FolderKanban, Globe, Globe2, Home, KeyRound, LayoutDashboard, Link2, LogOut, Webhook } from 'lucide-react';
import type { ReactNode } from 'react';
import FlashToast from '../components/FlashToast';
import ThemeToggle from '../components/ThemeToggle';
import type { SharedProps } from '../types';

export default function AppLayout({ children }: { children: ReactNode }) {
    const page = usePage<SharedProps>();
    const { auth, name } = page.props;
    const currentUrl = page.url;

    return (
        <div className="flex min-h-screen flex-col bg-slate-50 text-slate-900 transition-colors duration-200 dark:bg-slate-950 dark:text-slate-100">
            <header className="sticky top-0 z-30 border-b border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900">
                <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3 sm:px-6">
                    <div className="flex items-center gap-6">
                        <Link href="/dashboard" className="flex items-center gap-2.5 text-slate-900 dark:text-white">
                            <span className="flex size-9 items-center justify-center rounded-xl bg-indigo-600 text-white shadow-xs">
                                <Link2 className="size-5" />
                            </span>
                            <span className="text-lg font-bold tracking-tight">{name || 'Shortify'}</span>
                        </Link>

                        <nav className="hidden items-center gap-1 sm:flex">
                            <Link
                                href="/dashboard"
                                className={`inline-flex items-center gap-1.5 rounded-xl px-3 py-2 text-sm font-medium transition ${
                                    currentUrl.startsWith('/dashboard')
                                        ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                        : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white'
                                }`}
                            >
                                <LayoutDashboard className="size-4" />
                                <span>Dashboard</span>
                            </Link>
                            <Link
                                href="/links"
                                className={`inline-flex items-center gap-1.5 rounded-xl px-3 py-2 text-sm font-medium transition ${
                                    currentUrl.startsWith('/links')
                                        ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                        : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white'
                                }`}
                            >
                                <Link2 className="size-4" />
                                <span>My Links</span>
                            </Link>
                            <Link
                                href="/campaigns"
                                className={`inline-flex items-center gap-1.5 rounded-xl px-3 py-2 text-sm font-medium transition ${
                                    currentUrl.startsWith('/campaigns')
                                        ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                        : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white'
                                }`}
                            >
                                <FolderKanban className="size-4" />
                                <span>Campaigns</span>
                            </Link>
                            {auth.user?.is_admin && (
                                <Link
                                    href="/visitors"
                                    className={`inline-flex items-center gap-1.5 rounded-xl px-3 py-2 text-sm font-medium transition ${
                                        currentUrl.startsWith('/visitors')
                                            ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                            : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white'
                                    }`}
                                >
                                    <Globe className="size-4" />
                                    <span>Visitors</span>
                                </Link>
                            )}
                            <Link
                                href="/settings/tokens"
                                className={`inline-flex items-center gap-1.5 rounded-xl px-3 py-2 text-sm font-medium transition ${
                                    currentUrl.startsWith('/settings/tokens')
                                        ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                        : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white'
                                }`}
                            >
                                <KeyRound className="size-4" />
                                <span>API Tokens</span>
                            </Link>
                            <Link
                                href="/settings/domains"
                                className={`inline-flex items-center gap-1.5 rounded-xl px-3 py-2 text-sm font-medium transition ${
                                    currentUrl.startsWith('/settings/domains')
                                        ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                        : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white'
                                }`}
                            >
                                <Globe2 className="size-4" />
                                <span>Domains</span>
                            </Link>
                            <Link
                                href="/settings/webhooks"
                                className={`inline-flex items-center gap-1.5 rounded-xl px-3 py-2 text-sm font-medium transition ${
                                    currentUrl.startsWith('/settings/webhooks')
                                        ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                        : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white'
                                }`}
                            >
                                <Webhook className="size-4" />
                                <span>Webhooks</span>
                            </Link>
                            <Link
                                href="/"
                                className="inline-flex items-center gap-1.5 rounded-xl px-3 py-2 text-sm font-medium text-slate-600 transition hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white"
                            >
                                <Home className="size-4" />
                                <span>Home</span>
                            </Link>
                        </nav>
                    </div>

                    <div className="flex items-center gap-2.5">
                        <ThemeToggle />
                        <div className="hidden text-right sm:block">
                            <p className="text-sm font-medium text-slate-900 dark:text-slate-100">{auth.user?.name}</p>
                            <p className="text-xs text-slate-500 dark:text-slate-400">{auth.user?.email}</p>
                        </div>
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-medium text-slate-700 transition hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                        >
                            <LogOut className="size-4" />
                            <span>Sign Out</span>
                        </Link>
                    </div>
                </div>

                <nav className="flex items-center gap-1 overflow-x-auto border-t border-slate-100 px-4 py-2 sm:hidden dark:border-slate-800">
                    <Link
                        href="/dashboard"
                        className={`inline-flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium ${
                            currentUrl.startsWith('/dashboard')
                                ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                : 'text-slate-600 dark:text-slate-300'
                        }`}
                    >
                        <LayoutDashboard className="size-3.5" />
                        <span>Dashboard</span>
                    </Link>
                    <Link
                        href="/links"
                        className={`inline-flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium ${
                            currentUrl.startsWith('/links')
                                ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                : 'text-slate-600 dark:text-slate-300'
                        }`}
                    >
                        <Link2 className="size-3.5" />
                        <span>My Links</span>
                    </Link>
                    <Link
                        href="/campaigns"
                        className={`inline-flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium ${
                            currentUrl.startsWith('/campaigns')
                                ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                : 'text-slate-600 dark:text-slate-300'
                        }`}
                    >
                        <FolderKanban className="size-3.5" />
                        <span>Campaigns</span>
                    </Link>
                    {auth.user?.is_admin && (
                        <Link
                            href="/visitors"
                            className={`inline-flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium ${
                                currentUrl.startsWith('/visitors')
                                    ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                    : 'text-slate-600 dark:text-slate-300'
                            }`}
                        >
                            <Globe className="size-3.5" />
                            <span>Visitors</span>
                        </Link>
                    )}
                    <Link
                        href="/settings/tokens"
                        className={`inline-flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium ${
                            currentUrl.startsWith('/settings/tokens')
                                ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                : 'text-slate-600 dark:text-slate-300'
                        }`}
                    >
                        <KeyRound className="size-3.5" />
                        <span>API Tokens</span>
                    </Link>
                    <Link
                        href="/settings/domains"
                        className={`inline-flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium ${
                            currentUrl.startsWith('/settings/domains')
                                ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                : 'text-slate-600 dark:text-slate-300'
                        }`}
                    >
                        <Globe2 className="size-3.5" />
                        <span>Domains</span>
                    </Link>
                    <Link
                        href="/settings/webhooks"
                        className={`inline-flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium ${
                            currentUrl.startsWith('/settings/webhooks')
                                ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                : 'text-slate-600 dark:text-slate-300'
                        }`}
                    >
                        <Webhook className="size-3.5" />
                        <span>Webhooks</span>
                    </Link>
                    <Link
                        href="/"
                        className="inline-flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium text-slate-600 dark:text-slate-300"
                    >
                        <Home className="size-3.5" />
                        <span>Home</span>
                    </Link>
                </nav>
            </header>

            <main className="mx-auto w-full max-w-6xl grow px-4 py-8 sm:px-6">{children}</main>

            <FlashToast />
        </div>
    );
}
