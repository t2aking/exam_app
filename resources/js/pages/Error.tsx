import { Head, Link } from '@inertiajs/react';

import { buttonClass } from '../components/Button';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const messages: Record<number, string> = {
    403: 'このページを開く権限がありません。',
    404: 'ページが見つかりません。URL が正しいか確かめてください。',
    419: 'ページの有効期限が切れました。ページを読み込み直してから、もう一度操作してください。',
    429: '操作の回数が多すぎます。しばらくしてからやり直してください。',
    500: 'サーバーでエラーが起きました。時間をおいてもう一度試してください。',
    503: 'サーバーが一時的に使えません。時間をおいてもう一度試してください。',
};

export default function Error({ error }: Props) {
    return (
        <>
            <Head title={`エラー ${error.status}`} />

            <main className="flex min-h-screen items-center justify-center px-6">
                <div className="flex flex-col items-start gap-4">
                    <p className="text-sm font-medium text-ink-faint tabular-nums">エラー {error.status}</p>
                    <h1 className="text-xl font-bold">{messages[error.status] ?? error.message}</h1>
                    <Link href="/" className={buttonClass('secondary')}>
                        ホームに戻る
                    </Link>
                </div>
            </main>
        </>
    );
}
