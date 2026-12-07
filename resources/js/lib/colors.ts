export const campaignColorOptions = [
    {
        value: 'indigo',
        label: 'Indigo',
        badge: 'bg-indigo-100 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300',
    },
    {
        value: 'emerald',
        label: 'Emerald',
        badge: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/70 dark:text-emerald-300',
    },
    { value: 'sky', label: 'Sky', badge: 'bg-sky-100 text-sky-700 dark:bg-sky-950/70 dark:text-sky-300' },
    { value: 'amber', label: 'Amber', badge: 'bg-amber-100 text-amber-800 dark:bg-amber-950/70 dark:text-amber-300' },
    { value: 'rose', label: 'Rose', badge: 'bg-rose-100 text-rose-700 dark:bg-rose-950/70 dark:text-rose-300' },
    {
        value: 'violet',
        label: 'Violet',
        badge: 'bg-violet-100 text-violet-700 dark:bg-violet-950/70 dark:text-violet-300',
    },
    { value: 'slate', label: 'Slate', badge: 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-300' },
];

export function badgeClassForColor(color?: string): string {
    return (
        campaignColorOptions.find((opt) => opt.value === color)?.badge ??
        'bg-indigo-100 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
    );
}
