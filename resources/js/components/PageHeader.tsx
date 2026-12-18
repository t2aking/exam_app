import type { ReactNode } from 'react';

interface Props {
    title: string;
    description?: ReactNode;
    actions?: ReactNode;
}

export default function PageHeader({ title, description, actions }: Props) {
    return (
        <header className="flex flex-wrap items-end justify-between gap-4 border-b border-rule pb-4">
            <div className="flex flex-col gap-1">
                <h1 className="text-xl font-bold tracking-tight">{title}</h1>
                {description && <p className="max-w-prose text-sm text-ink-muted">{description}</p>}
            </div>
            {actions && <div className="flex flex-wrap gap-3">{actions}</div>}
        </header>
    );
}
