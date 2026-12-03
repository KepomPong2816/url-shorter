import { Globe, Monitor, Smartphone, Tablet, Bot } from 'lucide-react';

export function CountryBadge({ code, name }: { code: string; name: string }) {
    const flag = countryFlagEmoji(code);

    return (
        <span className="inline-flex items-center gap-2">
            {flag ? (
                <span aria-hidden className="text-base leading-none">
                    {flag}
                </span>
            ) : (
                <Globe className="size-4 shrink-0 text-slate-400" />
            )}
            <span className="font-medium text-slate-800 dark:text-slate-200">{name}</span>
            <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-500 uppercase dark:bg-slate-800 dark:text-slate-400">
                {code}
            </span>
        </span>
    );
}

export function DeviceLabel({ deviceType }: { deviceType: string }) {
    switch (deviceType) {
        case 'mobile':
            return (
                <span className="inline-flex items-center gap-1.5 capitalize">
                    <Smartphone className="size-3.5 text-indigo-600" />
                    Mobile
                </span>
            );
        case 'tablet':
            return (
                <span className="inline-flex items-center gap-1.5 capitalize">
                    <Tablet className="size-3.5 text-sky-600" />
                    Tablet
                </span>
            );
        case 'bot':
            return (
                <span className="inline-flex items-center gap-1.5 capitalize">
                    <Bot className="size-3.5 text-amber-600" />
                    Bot
                </span>
            );
        case 'desktop':
            return (
                <span className="inline-flex items-center gap-1.5 capitalize">
                    <Monitor className="size-3.5 text-emerald-600" />
                    Desktop
                </span>
            );
        default:
            return <span className="text-slate-500 capitalize">{deviceType}</span>;
    }
}

export function countryFlagEmoji(code: string): string | null {
    const upper = code.trim().toUpperCase();
    if (!/^[A-Z]{2}$/.test(upper) || upper === 'XX') {
        return null;
    }

    const base = 127397;
    return String.fromCodePoint(upper.charCodeAt(0) + base, upper.charCodeAt(1) + base);
}
