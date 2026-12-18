import type { ComponentProps } from 'react';

// 罫線で区切った面。影は付けない
export default function Card({ className = '', ...props }: ComponentProps<'section'>) {
    return <section className={`rounded-md border border-rule bg-surface p-6 ${className}`} {...props} />;
}
