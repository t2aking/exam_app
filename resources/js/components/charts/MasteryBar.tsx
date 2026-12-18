export interface Mastery {
    mastered: number;
    review: number;
    unanswered: number;
}

const parts = [
    { key: 'mastered', label: '正解済み', color: 'bg-correct' },
    { key: 'review', label: '復習待ち', color: 'bg-caution' },
    { key: 'unanswered', label: '未解答', color: 'bg-rule-strong' },
] as const;

// 1 本の帯を 3 つに分けた棒。色だけに頼らないよう、凡例に名前・数・割合を必ず出す
export default function MasteryBar({ mastery }: { mastery: Mastery }) {
    const total = mastery.mastered + mastery.review + mastery.unanswered;
    if (total === 0) return <p className="text-sm text-ink-faint">問題がありません</p>;

    return (
        <div className="flex flex-col gap-3">
            <div className="flex h-3 gap-[2px]" role="img" aria-label={describe(mastery, total)}>
                {parts.map((part) =>
                    mastery[part.key] > 0 ? (
                        <div
                            key={part.key}
                            className={`${part.color} first:rounded-l-sm last:rounded-r-sm`}
                            style={{ flexGrow: mastery[part.key] }}
                            title={`${part.label} ${mastery[part.key]} 問（${percent(mastery[part.key], total)}）`}
                        />
                    ) : null,
                )}
            </div>
            <ul className="flex flex-wrap gap-x-5 gap-y-1 text-sm">
                {parts.map((part) => (
                    <li key={part.key} className="flex items-center gap-2">
                        <span className={`size-2.5 rounded-sm ${part.color}`} aria-hidden="true" />
                        <span>{part.label}</span>
                        <span className="font-medium tabular-nums">{mastery[part.key]} 問</span>
                        <span className="text-ink-faint tabular-nums">{percent(mastery[part.key], total)}</span>
                    </li>
                ))}
            </ul>
        </div>
    );
}

function percent(value: number, total: number) {
    return `${Math.round((value / total) * 100)}%`;
}

function describe(mastery: Mastery, total: number) {
    return parts.map((p) => `${p.label} ${mastery[p.key]} 問（${percent(mastery[p.key], total)}）`).join('、');
}
