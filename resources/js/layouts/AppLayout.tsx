import { Link, usePage } from '@inertiajs/react';
import {
    ChevronDown,
    FolderKanban,
    Globe,
    Globe2,
    Home,
    KeyRound,
    LayoutDashboard,
    Link2,
    LogOut,
    Settings,
    Webhook,
} from 'lucide-react';
import type { ReactNode } from 'react';
import { useEffect, useRef, useState } from 'react';
import FlashToast from '../components/FlashToast';
import ThemeToggle from '../components/ThemeToggle';
import type { SharedProps } from '../types';

export default function AppLayout({ children }: { children: ReactNode }) {
    const page = usePage<SharedProps>();
    const { auth, name } = page.props;
    const currentUrl = page.url;

    const [settingsOpen, setSettingsOpen] = useState(false);
    const settingsRef = useRef<HTMLDivElement>(null);
    const isSettingsActive = currentUrl.startsWith('/settings');

    useEffect(() => {
        setSettingsOpen(false);
    }, [currentUrl]);

    useEffect(() => {
        if (!settingsOpen) {
            return;
        }
        function handleClickOutside(event: MouseEvent) {
            if (settingsRef.current && !settingsRef.current.contains(event.target as Node)) {
                setSettingsOpen(false);
            }
        }
        function handleKeyDown(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                setSettingsOpen(false);
            }
        }
        document.addEventListener('mousedown', handleClickOutside);
        document.addEventListener('keydown', handleKeyDown);
        return () => {
            document.removeEventListener('mousedown', handleClickOutside);
            document.removeEventListener('keydown', handleKeyDown);
        };
    }, [settingsOpen]);

    const navItemClass = (active: boolean) =>
        `inline-flex items-center gap-1.5 rounded-xl px-3 py-2 text-sm font-medium transition active:scale-[0.98] ${
            active
                ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white'
        }`;

    const mobileNavItemClass = (active: boolean) =>
        `inline-flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition ${
            active
                ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                : 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'
        }`;

    return (
        <div className="flex min-h-screen flex-col bg-slate-50 text-slate-900 transition-colors duration-200 dark:bg-slate-950 dark:text-slate-100">
            <header className="sticky top-0 z-30 border-b border-slate-200/80 bg-white/85 backdrop-blur-md dark:border-slate-800/80 dark:bg-slate-900/85">
                <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3 sm:px-6">
                    <div className="flex items-center gap-6">
                        <Link
                            href="/dashboard"
                            className="group flex items-center gap-2.5 text-slate-900 dark:text-white"
                        >
                            <span className="flex size-9 items-center justify-center rounded-xl bg-indigo-600 text-white shadow-xs transition group-hover:scale-105 group-hover:bg-indigo-700">
                                <Link2 className="size-5" />
                            </span>
                            <span className="text-lg font-bold tracking-tight">{name || 'Shortify'}</span>
                        </Link>

                        <nav className="hidden items-center gap-1 sm:flex">
                            <Link href="/dashboard" className={navItemClass(currentUrl.startsWith('/dashboard'))}>
                                <LayoutDashboard className="size-4" />
                                <span>Dashboard</span>
                            </Link>
                            <Link href="/links" className={navItemClass(currentUrl.startsWith('/links'))}>
                                <Link2 className="size-4" />
                                <span>My Links</span>
                            </Link>
                            <Link href="/campaigns" className={navItemClass(currentUrl.startsWith('/campaigns'))}>
                                <FolderKanban className="size-4" />
                                <span>Campaigns</span>
                            </Link>
                            {auth.user?.is_admin && (
                                <Link href="/visitors" className={navItemClass(currentUrl.startsWith('/visitors'))}>
                                    <Globe className="size-4" />
                                    <span>Visitors</span>
                                </Link>
                            )}

                            <div className="relative" ref={settingsRef}>
                                <button
                                    type="button"
                                    onClick={() => setSettingsOpen((prev) => !prev)}
                                    aria-expanded={settingsOpen}
                                    aria-haspopup="menu"
                                    className={navItemClass(isSettingsActive)}
                                >
                                    <Settings className="size-4" />
                                    <span>Settings</span>
                                    <ChevronDown
                                        className={`size-3.5 transition-transform duration-200 ${settingsOpen ? 'rotate-180' : ''}`}
                                    />
                                </button>

                                {settingsOpen && (
                                    <div
                                        role="menu"
                                        className="animate-scale-in absolute left-0 mt-2 w-56 origin-top-left rounded-2xl border border-slate-200 bg-white p-1.5 shadow-lg ring-1 ring-black/5 dark:border-slate-700 dark:bg-slate-900 dark:ring-white/5"
                                    >
                                        <Link
                                            role="menuitem"
                                            href="/settings/tokens"
                                            className={`flex items-center gap-2.5 rounded-xl px-3 py-2.5 text-sm font-medium transition ${
                                                currentUrl.startsWith('/settings/tokens')
                                                    ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                                    : 'text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-800'
                                            }`}
                                        >
                                            <KeyRound className="size-4 shrink-0" />
                                            <div>
                                                <p className="leading-tight">API Tokens</p>
                                                <p className="text-[11px] font-normal text-slate-500 dark:text-slate-400">
                                                    REST API v1 keys
                                                </p>
                                            </div>
                                        </Link>
                                        <Link
                                            role="menuitem"
                                            href="/settings/domains"
                                            className={`flex items-center gap-2.5 rounded-xl px-3 py-2.5 text-sm font-medium transition ${
                                                currentUrl.startsWith('/settings/domains')
                                                    ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                                    : 'text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-800'
                                            }`}
                                        >
                                            <Globe2 className="size-4 shrink-0" />
                                            <div>
                                                <p className="leading-tight">Custom Domains</p>
                                                <p className="text-[11px] font-normal text-slate-500 dark:text-slate-400">
                                                    Branded short links
                                                </p>
                                            </div>
                                        </Link>
                                        <Link
                                            role="menuitem"
                                            href="/settings/webhooks"
                                            className={`flex items-center gap-2.5 rounded-xl px-3 py-2.5 text-sm font-medium transition ${
                                                currentUrl.startsWith('/settings/webhooks')
                                                    ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                                                    : 'text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-800'
                                            }`}
                                        >
                                            <Webhook className="size-4 shrink-0" />
                                            <div>
                                                <p className="leading-tight">Webhooks</p>
                                                <p className="text-[11px] font-normal text-slate-500 dark:text-slate-400">
                                                    Real-time events
                                                </p>
                                            </div>
                                        </Link>
                                    </div>
                                )}
                            </div>

                            <Link href="/" className={navItemClass(false)}>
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
                            className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-medium text-slate-700 transition hover:bg-slate-50 active:scale-[0.98] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                        >
                            <LogOut className="size-4" />
                            <span>Sign Out</span>
                        </Link>
                    </div>
                </div>

                <nav className="flex items-center gap-1 overflow-x-auto border-t border-slate-100 px-4 py-2 sm:hidden dark:border-slate-800">
                    <Link href="/dashboard" className={mobileNavItemClass(currentUrl.startsWith('/dashboard'))}>
                        <LayoutDashboard className="size-3.5" />
                        <span>Dashboard</span>
                    </Link>
                    <Link href="/links" className={mobileNavItemClass(currentUrl.startsWith('/links'))}>
                        <Link2 className="size-3.5" />
                        <span>My Links</span>
                    </Link>
                    <Link href="/campaigns" className={mobileNavItemClass(currentUrl.startsWith('/campaigns'))}>
                        <FolderKanban className="size-3.5" />
                        <span>Campaigns</span>
                    </Link>
                    {auth.user?.is_admin && (
                        <Link href="/visitors" className={mobileNavItemClass(currentUrl.startsWith('/visitors'))}>
                            <Globe className="size-3.5" />
                            <span>Visitors</span>
                        </Link>
                    )}
                    <Link
                        href="/settings/tokens"
                        className={mobileNavItemClass(currentUrl.startsWith('/settings/tokens'))}
                    >
                        <KeyRound className="size-3.5" />
                        <span>API Tokens</span>
                    </Link>
                    <Link
                        href="/settings/domains"
                        className={mobileNavItemClass(currentUrl.startsWith('/settings/domains'))}
                    >
                        <Globe2 className="size-3.5" />
                        <span>Domains</span>
                    </Link>
                    <Link
                        href="/settings/webhooks"
                        className={mobileNavItemClass(currentUrl.startsWith('/settings/webhooks'))}
                    >
                        <Webhook className="size-3.5" />
                        <span>Webhooks</span>
                    </Link>
                    <Link href="/" className={mobileNavItemClass(false)}>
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
