import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedProps } from '../types';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <div className="min-h-screen bg-white text-gray-900">
            <header className="border-b border-gray-200">
                <nav className="mx-auto flex max-w-4xl items-center gap-6 px-6 py-3 text-sm">
                    <Link href="/" className="font-semibold">
                        想定問題集
                    </Link>
                    <Link href="/practice/create" className="text-gray-600 hover:text-gray-900">
                        問題を解く
                    </Link>
                    <Link href="/question-imports/create" className="text-gray-600 hover:text-gray-900">
                        問題の取り込み
                    </Link>
                    {auth.user && (
                        <div className="ml-auto flex items-center gap-4">
                            <span className="text-gray-600">{auth.user.name}</span>
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="rounded-md border border-gray-300 px-3 py-1 hover:bg-gray-50"
                            >
                                ログアウト
                            </Link>
                        </div>
                    )}
                </nav>
            </header>
            {children}
        </div>
    );
}
