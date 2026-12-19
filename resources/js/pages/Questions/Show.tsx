import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Badge from '../../components/Badge';
import { ButtonLink } from '../../components/Button';
import Card from '../../components/Card';
import Markdown from '../../components/Markdown';
import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';

type Status = 'unanswered' | 'review' | 'mastered';

interface Choice {
    key: string;
    body: string;
    correct: boolean;
    explanation: string | null;
}

interface Question {
    id: number;
    external_id: string;
    exam: { id: number; name: string };
    category: string;
    format: 'single' | 'multiple';
    body: string;
    explanation: string | null;
    choices: Choice[];
    retired: boolean;
    status: Status;
    review_remaining: number;
    answered: number;
    correct: number;
    accuracy: number | null;
}

interface Attempt {
    id: number;
    answered_at: string;
    correct: boolean;
    selected: { key: string; body: string | null }[];
}

interface Props {
    question: Question;
    attempts: Attempt[];
}

export default function Show({ question, attempts }: Props) {
    return (
        <AppLayout>
            <Head title={`${question.external_id} - ${question.exam.name}`} />

            <PageHeader
                title={question.external_id}
                description={
                    <>
                        {question.exam.name}
                        <span aria-hidden="true"> ／ </span>
                        {question.category}
                    </>
                }
                actions={
                    <ButtonLink href={`/exams/${question.exam.id}/questions`} variant="secondary">
                        問題の一覧
                    </ButtonLink>
                }
            />

            <Record question={question} />

            <Card className="flex flex-col gap-5">
                <Markdown size="base" className="text-ink">
                    {question.body}
                </Markdown>
                {question.format === 'multiple' && (
                    <p className="text-sm font-medium text-accent">当てはまるものをすべて選ぶ問題です。</p>
                )}

                <ol className="flex flex-col gap-2">
                    {question.choices.map((choice, i) => (
                        <li
                            key={choice.key}
                            className={`flex items-start gap-3 rounded-md border px-4 py-3 ${
                                choice.correct ? 'border-correct bg-correct-soft' : 'border-rule bg-surface'
                            }`}
                        >
                            <span className="mt-0.5 min-w-6 rounded-sm border border-rule-strong bg-surface px-1.5 text-center text-xs font-medium text-ink-muted">
                                {i + 1}
                            </span>
                            <div className="flex grow flex-col gap-1">
                                <Markdown className={choice.correct ? '[&_p]:inline [&_p]:marker' : ''}>
                                    {choice.body}
                                </Markdown>
                                {choice.explanation && (
                                    <Markdown className="text-ink-muted">{choice.explanation}</Markdown>
                                )}
                            </div>
                            {choice.correct && <span className="shrink-0 text-sm font-bold text-correct">✓ 正解</span>}
                        </li>
                    ))}
                </ol>

                {question.explanation && (
                    <div className="rounded-md border-l-4 border-accent bg-paper px-5 py-4">
                        <p className="mb-1 text-sm font-bold text-accent">解説</p>
                        <Markdown>{question.explanation}</Markdown>
                    </div>
                )}
            </Card>

            <Card padded={false} className="overflow-hidden">
                <h2 className="px-6 pt-5 pb-3 font-bold">解答履歴</h2>
                {attempts.length === 0 ? (
                    <p className="mx-6 mb-6 flex h-24 items-center justify-center rounded-sm border border-dashed border-rule text-sm text-ink-faint">
                        まだ解いていません
                    </p>
                ) : (
                    <table className="w-full text-left text-sm">
                        <thead className="border-y border-rule bg-paper whitespace-nowrap text-ink-muted">
                            <tr>
                                <th className="py-2 pr-4 pl-6 font-medium">日時</th>
                                <th className="py-2 pr-4 font-medium">正誤</th>
                                <th className="py-2 pr-6 font-medium">選んだ選択肢</th>
                            </tr>
                        </thead>
                        <tbody>
                            {attempts.map((a) => (
                                <tr key={a.id} className="border-b border-rule align-top last:border-0">
                                    <td className="py-3 pr-4 pl-6 whitespace-nowrap tabular-nums">{a.answered_at}</td>
                                    <td className="py-3 pr-4 whitespace-nowrap">
                                        {a.correct ? (
                                            <span className="font-bold text-correct">✓ 正解</span>
                                        ) : (
                                            <span className="font-bold text-wrong">✗ 不正解</span>
                                        )}
                                    </td>
                                    <td className="py-3 pr-6">
                                        <ul className="flex flex-col gap-1">
                                            {a.selected.map((s) => (
                                                <li key={s.key}>
                                                    {s.body === null ? (
                                                        <span className="text-ink-faint">
                                                            （取り込み直しで削除された選択肢）
                                                        </span>
                                                    ) : (
                                                        <span className="line-clamp-2">{plain(s.body)}</span>
                                                    )}
                                                </li>
                                            ))}
                                        </ul>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </Card>
        </AppLayout>
    );
}

const statuses: Record<Status, { label: string; tone: 'neutral' | 'caution' | 'correct' }> = {
    unanswered: { label: '未解答', tone: 'neutral' },
    review: { label: '復習待ち', tone: 'caution' },
    mastered: { label: '正解済み', tone: 'correct' },
};

function Record({ question }: { question: Question }) {
    const status = statuses[question.status];

    return (
        <dl className="grid grid-cols-2 gap-4 md:grid-cols-4">
            <Figure label="状態">
                <span className="flex flex-wrap items-center gap-1.5">
                    <Badge tone={status.tone}>{status.label}</Badge>
                    {question.retired && <Badge>廃止</Badge>}
                </span>
                {question.status === 'review' && (
                    <span className="mt-1 block text-sm text-ink-muted">
                        あと <span className="font-bold text-ink tabular-nums">{question.review_remaining}</span>{' '}
                        回続けて正解で復習から外れます
                    </span>
                )}
            </Figure>
            <Figure label="解答数">
                <span className="text-xl font-bold tabular-nums">{question.answered} 回</span>
            </Figure>
            <Figure label="正解数">
                <span className="text-xl font-bold tabular-nums">{question.correct} 回</span>
            </Figure>
            <Figure label="正答率">
                <span className="text-xl font-bold tabular-nums">
                    {question.accuracy === null ? '-' : `${Math.round(question.accuracy * 100)}%`}
                </span>
            </Figure>
        </dl>
    );
}

function Figure({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="flex flex-col gap-1 rounded-md border border-rule bg-surface px-5 py-4">
            <dt className="text-sm text-ink-muted">{label}</dt>
            <dd>{children}</dd>
        </div>
    );
}

// 表の中では Markdown の太字とコードの記号を外して 1 行の文として出す
function plain(body: string) {
    return body.replace(/\*\*|`/g, '');
}
