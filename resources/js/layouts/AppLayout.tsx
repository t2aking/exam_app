import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedProps } from '../types';

const navigation = [
    {
        href: '/',
        label: 'ホーム',
        matches: (url: string) => url === '/' || url.startsWith('/exams/') || url.startsWith('/questions/'),
    },
    { href: '/practice/create', label: '問題を解く', matches: (url: string) => url.startsWith('/practice') },
    {
        href: '/stats',
        label: '学習の記録',
        matches: (url: string) => url === '/stats',
    },
    {
        href: '/question-imports/create',
        label: '問題の取り込み',
        matches: (url: string) => url.startsWith('/question-imports'),
    },
];

interface Props {
    children: ReactNode;
    // 問題を解く画面など、読むことに集中させたいページは本文の幅を狭くする
    width?: 'default' | 'narrow';
}

export default function AppLayout({ children, width = 'default' }: Props) {
    const { props, url } = usePage<SharedProps>();
    const path = url.split('?')[0];

    return (
        <div className="min-h-screen">
            <header className="border-b border-rule bg-surface">
                <nav className="mx-auto flex max-w-4xl items-stretch gap-8 px-6 text-sm" aria-label="メインメニュー">
                    <Link href="/" className="flex items-center py-3 text-base font-bold tracking-tight">
                        想定問題集
                    </Link>
                    <ul className="flex items-stretch gap-1">
                        {navigation.map((item) => {
                            const current = item.matches(path);

                            return (
                                <li key={item.href} className="flex">
                                    <Link
                                        href={item.href}
                                        aria-current={current ? 'page' : undefined}
                                        className={`flex items-center border-b-2 px-3 ${
                                            current
                                                ? 'border-accent font-medium text-accent'
                                                : 'border-transparent text-ink-muted hover:text-ink'
                                        }`}
                                    >
                                        {item.label}
                                    </Link>
                                </li>
                            );
                        })}
                    </ul>
                    {props.auth.user && (
                        <div className="ml-auto flex items-center gap-4">
                            <span className="text-ink-muted">{props.auth.user.name}</span>
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="rounded-md px-3 py-1.5 text-ink-muted hover:bg-accent-soft hover:text-accent"
                            >
                                ログアウト
                            </Link>
                        </div>
                    )}
                </nav>
            </header>
            <main
                className={`mx-auto flex flex-col gap-8 px-6 py-10 ${width === 'narrow' ? 'max-w-3xl' : 'max-w-4xl'}`}
            >
                {children}
            </main>
        </div>
    );
}
