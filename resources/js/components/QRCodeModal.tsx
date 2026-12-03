import { Download, ExternalLink, QrCode, X } from 'lucide-react';
import { useState } from 'react';
import type { LinkItem } from '../types';
import CopyButton from './CopyButton';

interface QRCodeModalProps {
    link: LinkItem | null;
    onClose: () => void;
}

function withSizeAndFormat(baseUrl: string, format: 'svg' | 'png', size: number, download = false) {
    const clean = baseUrl.split('?')[0];
    const params = new URLSearchParams({
        format,
        size: String(size),
    });
    if (download) {
        params.set('download', '1');
    }

    return `${clean}?${params.toString()}`;
}

export default function QRCodeModal({ link, onClose }: QRCodeModalProps) {
    const [size, setSize] = useState<number>(512);

    if (!link) {
        return null;
    }

    const previewUrl = withSizeAndFormat(link.qr_svg_url, 'svg', 512, false);
    const svgDownloadUrl = withSizeAndFormat(link.qr_svg_url, 'svg', size, true);
    const pngDownloadUrl = withSizeAndFormat(link.qr_png_url, 'png', size, true);

    return (
        <div
            className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs dark:bg-black/70"
            role="dialog"
            aria-modal="true"
            aria-label={`QR Code for ${link.slug}`}
        >
            <div className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-xl dark:border-slate-800 dark:bg-slate-900">
                <div className="flex items-start justify-between gap-4">
                    <div className="flex items-center gap-2.5">
                        <div className="flex size-9 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600 dark:bg-indigo-950/70 dark:text-indigo-400">
                            <QrCode className="size-5" />
                        </div>
                        <div>
                            <h3 className="text-base font-semibold text-slate-900 dark:text-white">Link QR Code</h3>
                            <p className="text-xs text-slate-500 dark:text-slate-400">/{link.slug}</p>
                        </div>
                    </div>
                    <button
                        type="button"
                        onClick={onClose}
                        aria-label="Close QR modal"
                        className="rounded-lg p-1.5 text-slate-400 transition hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-200"
                    >
                        <X className="size-5" />
                    </button>
                </div>

                <div className="mt-5 flex flex-col items-center rounded-2xl border border-slate-200 bg-slate-50 p-6 dark:border-slate-800 dark:bg-slate-950">
                    <img
                        src={previewUrl}
                        alt={`QR Code for ${link.short_url}`}
                        className="size-52 rounded-xl border border-slate-200 bg-white p-3 shadow-xs"
                    />
                    <div className="mt-4 flex w-full items-center justify-between gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-700 dark:bg-slate-900">
                        <a
                            href={link.short_url}
                            target="_blank"
                            rel="noreferrer"
                            className="inline-flex min-w-0 items-center gap-1.5 truncate text-xs font-medium text-indigo-600 hover:underline dark:text-indigo-400"
                        >
                            <span className="truncate">{link.short_url}</span>
                            <ExternalLink className="size-3.5 shrink-0" />
                        </a>
                        <CopyButton value={link.short_url} />
                    </div>
                </div>

                <div className="mt-4">
                    <label htmlFor="qr-size" className="block text-xs font-medium text-slate-600 dark:text-slate-400">
                        Download Resolution
                    </label>
                    <select
                        id="qr-size"
                        value={size}
                        onChange={(e) => setSize(Number(e.target.value))}
                        className="mt-1.5 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm text-slate-800 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                    >
                        <option value={256}>256 × 256 px (Compact)</option>
                        <option value={512}>512 × 512 px (Standard)</option>
                        <option value={1024}>1024 × 1024 px (Print Quality)</option>
                    </select>
                </div>

                <div className="mt-5 grid grid-cols-2 gap-3">
                    <a
                        href={svgDownloadUrl}
                        className="inline-flex items-center justify-center gap-2 rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm font-medium text-slate-700 transition hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                    >
                        <Download className="size-4" />
                        <span>Download SVG</span>
                    </a>
                    <a
                        href={pngDownloadUrl}
                        className="inline-flex items-center justify-center gap-2 rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-medium text-white transition hover:bg-indigo-700"
                    >
                        <Download className="size-4" />
                        <span>Download PNG</span>
                    </a>
                </div>
            </div>
        </div>
    );
}
