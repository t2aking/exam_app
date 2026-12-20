import { router } from '@inertiajs/react';

interface Props {
    marked: boolean;
    onClick: () => void;
    title?: string;
    compact?: boolean;
}

// 「あとで見直す」印の付け外し。状態は色だけでなく記号と言葉でも示す
export default function BookmarkButton({ marked, onClick, title, compact = false }: Props) {
    const label = marked ? '見直す印あり' : 'あとで見直す';

    return (
        <button
            type="button"
            aria-pressed={marked}
            aria-label={compact ? label : undefined}
            onClick={onClick}
            title={title ?? label}
            className={`rounded-md border text-sm font-medium whitespace-nowrap transition-colors ${compact ? 'px-1.5 py-0.5' : 'px-2.5 py-1'} ${
                marked
                    ? 'border-caution/40 bg-caution-soft text-caution'
                    : 'border-rule-strong bg-surface text-ink-muted hover:border-accent hover:text-accent'
            }`}
        >
            {marked ? '★' : '☆'}
            {!compact && ` ${label}`}
        </button>
    );
}

// ページを開き直して印を付け外しする（問題の詳細・一覧用）
export function toggleBookmark(questionId: number, marked: boolean) {
    const url = `/questions/${questionId}/bookmark`;
    if (marked) router.delete(url, { preserveScroll: true, preserveState: true });
    else router.post(url, {}, { preserveScroll: true, preserveState: true });
}
