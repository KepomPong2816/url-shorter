import { Moon, Sun } from 'lucide-react';
import { useEffect, useState } from 'react';

const STORAGE_KEY = 'shortify-theme';
const THEME_EVENT = 'shortify-theme-change';

function getIsDark(): boolean {
    if (typeof document === 'undefined') {
        return false;
    }
    return document.documentElement.classList.contains('dark');
}

export default function ThemeToggle({ className = '' }: { className?: string }) {
    const [isDark, setIsDark] = useState(false);

    useEffect(() => {
        setIsDark(getIsDark());

        const sync = () => setIsDark(getIsDark());
        const onStorage = (event: StorageEvent) => {
            if (event.key !== STORAGE_KEY && event.key !== null) {
                return;
            }
            const nextDark = event.newValue === 'dark';
            document.documentElement.classList.toggle('dark', nextDark);
            setIsDark(nextDark);
        };
        window.addEventListener(THEME_EVENT, sync);
        window.addEventListener('storage', onStorage);

        return () => {
            window.removeEventListener(THEME_EVENT, sync);
            window.removeEventListener('storage', onStorage);
        };
    }, []);

    function toggleTheme() {
        const nextDark = !getIsDark();
        document.documentElement.classList.toggle('dark', nextDark);
        try {
            localStorage.setItem(STORAGE_KEY, nextDark ? 'dark' : 'light');
        } catch {
            // Ignore storage errors in restricted environments...
        }
        setIsDark(nextDark);
        window.dispatchEvent(new Event(THEME_EVENT));
    }

    return (
        <button
            type="button"
            onClick={toggleTheme}
            aria-label={isDark ? 'Switch to light mode' : 'Switch to dark mode'}
            title={isDark ? 'Switch to light mode' : 'Switch to dark mode'}
            className={`inline-flex size-9 items-center justify-center rounded-xl border border-slate-200 bg-white text-slate-600 transition hover:bg-slate-100 hover:text-slate-900 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white ${className}`}
        >
            {isDark ? <Sun className="size-4 text-amber-400" /> : <Moon className="size-4" />}
        </button>
    );
}
