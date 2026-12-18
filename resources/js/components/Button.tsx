import { Link } from '@inertiajs/react';
import type { ComponentProps, ReactNode } from 'react';

type Variant = 'primary' | 'secondary' | 'ghost';

const base =
    'inline-flex items-center justify-center gap-2 rounded-md px-4 py-2 text-sm font-medium transition-colors disabled:pointer-events-none disabled:opacity-40';

const variants: Record<Variant, string> = {
    primary: 'bg-accent text-white hover:bg-accent-hover',
    secondary: 'border border-rule-strong bg-surface text-ink hover:border-accent hover:text-accent',
    ghost: 'text-ink-muted hover:bg-accent-soft hover:text-accent',
};

export function buttonClass(variant: Variant = 'primary', className = '') {
    return `${base} ${variants[variant]} ${className}`;
}

type ButtonProps = ComponentProps<'button'> & { variant?: Variant };

export function Button({ variant = 'primary', className = '', type = 'button', ...props }: ButtonProps) {
    return <button type={type} className={buttonClass(variant, className)} {...props} />;
}

type ButtonLinkProps = ComponentProps<typeof Link> & { variant?: Variant; children: ReactNode };

// Inertia の Link をボタンの見た目で使う（ページ移動や、method="post" での送信）
export function ButtonLink({ variant = 'primary', className = '', ...props }: ButtonLinkProps) {
    return <Link className={buttonClass(variant, className)} {...props} />;
}
