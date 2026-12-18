import type { ComponentProps } from 'react';

type Props = ComponentProps<'section'> & {
    // 表などを端まで広げたいときは false にする
    padded?: boolean;
};

// 罫線で区切った面。影は付けない
export default function Card({ padded = true, className = '', ...props }: Props) {
    return (
        <section
            className={`rounded-md border border-rule bg-surface ${padded ? 'p-6' : ''} ${className}`}
            {...props}
        />
    );
}
