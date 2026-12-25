import { CalendarClock, Download, ExternalLink, Link2, QrCode } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import type { LinkItem } from '../types';
import CopyButton from './CopyButton';

interface LinkResultCardProps {
    link: LinkItem;
    autoScroll?: boolean;
}

export default function LinkResultCard({ link, autoScroll = false }: LinkResultCardProps) {
    const [activeMode, setActiveMode] = useState<'both' | 'url' | 'qr'>('both');
    const [qrLoaded, setQrLoaded] = useState(false);
    const cardRef = useRef<HTMLDivElement>(null);

    const svgDownloadUrl = `${link.qr_svg_url.split('?')[0]}?format=svg&size=512&download=1`;
    const pngDownloadUrl = `${link.qr_png_url.split('?')[0]}?format=png&size=512&download=1`;

    useEffect(() => {
        setQrLoaded(false);
    }, [link.qr_svg_url]);

    useEffect(() => {
        if (!autoScroll) {
            return;
        }
        cardRef.current?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }, [link.id, autoScroll]);

    return (
        <div
            ref={cardRef}
            className="animate-slide-up rounded-2xl border border-indigo-200 bg-white p-5 shadow-md ring-1 ring-indigo-100/90 transition-shadow hover:shadow-lg dark:border-indigo-900/70 dark:bg-slate-900 dark:ring-indigo-950/70"
        >
            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-4 dark:border-slate-800">
                <div>
                    <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-700 dark:bg-emerald-950/70 dark:text-emerald-300">
                        <span className="size-1.5 rounded-full bg-emerald-500 animate-pulse" />
                        Ready to Share
                    </span>
                    <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                        Choose your share format: copy the short link or download the QR code.
                    </p>
                </div>

                <div className="inline-flex rounded-xl border border-slate-200 bg-slate-50 p-1 text-xs font-medium dark:border-slate-700 dark:bg-slate-950">
                    <button
                        type="button"
                        onClick={() => setActiveMode('both')}
                        className={`rounded-lg px-3 py-1.5 transition active:scale-[0.98] ${
                            activeMode === 'both'
                                ? 'bg-white text-slate-900 shadow-xs dark:bg-slate-800 dark:text-white'
                                : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white'
                        }`}
                    >
                        Both
                    </button>
                    <button
                        type="button"
                        onClick={() => setActiveMode('url')}
                        className={`inline-flex items-center gap-1 rounded-lg px-3 py-1.5 transition active:scale-[0.98] ${
                            activeMode === 'url'
                                ? 'bg-white text-slate-900 shadow-xs dark:bg-slate-800 dark:text-white'
                                : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white'
                        }`}
                    >
                        <Link2 className="size-3.5" />
                        Short URL
                    </button>
                    <button
                        type="button"
                        onClick={() => setActiveMode('qr')}
                        className={`inline-flex items-center gap-1 rounded-lg px-3 py-1.5 transition active:scale-[0.98] ${
                            activeMode === 'qr'
                                ? 'bg-white text-slate-900 shadow-xs dark:bg-slate-800 dark:text-white'
                                : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white'
                        }`}
                    >
                        <QrCode className="size-3.5" />
                        QR Code
                    </button>
                </div>
            </div>

            <div className={`mt-4 grid gap-5 ${activeMode === 'both' ? 'md:grid-cols-[1fr_auto]' : 'grid-cols-1'}`}>
                {activeMode !== 'qr' && (
                    <div className="flex flex-col justify-between gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950">
                        <div>
                            <p className="text-xs font-medium tracking-wide text-slate-500 uppercase dark:text-slate-400">
                                Shortened URL
                            </p>
                            <div className="mt-2 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-indigo-200 bg-white px-3.5 py-2.5 shadow-2xs dark:border-indigo-900/60 dark:bg-slate-900">
                                <a
                                    href={link.short_url}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="inline-flex min-w-0 items-center gap-1.5 text-base font-semibold text-indigo-600 hover:underline dark:text-indigo-400"
                                >
                                    <span className="truncate">{link.short_url}</span>
                                    <ExternalLink className="size-4 shrink-0" />
                                </a>
                                <CopyButton value={link.short_url} label="Copy URL" />
                            </div>
                        </div>

                        <div className="space-y-1.5 text-xs text-slate-600 dark:text-slate-400">
                            <p className="truncate">
                                <span className="font-medium text-slate-700 dark:text-slate-300">Destination:</span>{' '}
                                {link.original_url}
                            </p>
                            {link.expires_at && (
                                <p className="inline-flex items-center gap-1.5 text-slate-500 dark:text-slate-400">
                                    <CalendarClock className="size-3.5" />
                                    Expires on {new Date(link.expires_at).toLocaleString('en-US')}
                                </p>
                            )}
                        </div>
                    </div>
                )}

                {activeMode !== 'url' && (
                    <div className="flex flex-col items-center justify-between gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950">
                        <p className="text-xs font-medium tracking-wide text-slate-500 uppercase dark:text-slate-400">
                            Instant QR Code
                        </p>
                        <div className="relative size-36 overflow-hidden rounded-xl border border-slate-200 bg-white p-2 shadow-xs">
                            {!qrLoaded && <div className="skeleton-shimmer absolute inset-2 rounded-lg" />}
                            <img
                                src={link.qr_svg_url}
                                alt={`QR Code for ${link.short_url}`}
                                onLoad={() => setQrLoaded(true)}
                                onError={() => setQrLoaded(true)}
                                className={`size-full object-contain transition-opacity duration-300 ${
                                    qrLoaded ? 'opacity-100' : 'opacity-0'
                                }`}
                            />
                        </div>
                        <div className="flex w-full items-center justify-center gap-2">
                            <a
                                href={svgDownloadUrl}
                                className="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-100 active:scale-[0.98] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                            >
                                <Download className="size-3.5" />
                                SVG
                            </a>
                            <a
                                href={pngDownloadUrl}
                                className="inline-flex items-center gap-1 rounded-lg bg-indigo-600 px-2.5 py-1.5 text-xs font-medium text-white transition hover:bg-indigo-700 active:scale-[0.98]"
                            >
                                <Download className="size-3.5" />
                                PNG
                            </a>
                        </div>
                    </div>
                )}
            </div>
        </div>
    );
}
