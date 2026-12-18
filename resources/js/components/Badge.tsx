import type { ReactNode } from 'react';

type Tone = 'neutral' | 'accent' | 'correct' | 'wrong' | 'caution';

const tones: Record<Tone, string> = {
    neutral: 'bg-paper text-ink-muted border-rule',
    accent: 'bg-accent-soft text-accent border-accent/20',
    correct: 'bg-correct-soft text-correct border-correct/20',
    wrong: 'bg-wrong-soft text-wrong border-wrong/20',
    caution: 'bg-caution-soft text-caution border-caution/20',
};

export default function Badge({ tone = 'neutral', children }: { tone?: Tone; children: ReactNode }) {
    return (
        <span className={`inline-flex items-center rounded-sm border px-1.5 py-0.5 text-xs font-medium ${tones[tone]}`}>
            {children}
        </span>
    );
}
