import { Head } from '@inertiajs/react';

import { ButtonLink } from '../components/Button';
import Card from '../components/Card';
import ActivityChart, { type DayStat } from '../components/charts/ActivityChart';
import MasteryBar, { type Mastery } from '../components/charts/MasteryBar';
import PageHeader from '../components/PageHeader';
import AppLayout from '../layouts/AppLayout';

interface CategorySummary {
    id: number;
    name: string;
    questions_count: number;
    review_count: number;
    answered: number;
    correct: number;
    accuracy: number | null;
}

interface ExamSummary {
    id: number;
    name: string;
    questions_count: number;
    review_count: number;
    answered: number;
    correct: number;
    mastery: Mastery;
    recent_days: DayStat[];
    categories: CategorySummary[];
}

export default function Home({ exams }: { exams: ExamSummary[] }) {
    return (
        <AppLayout>
            <Head title="ホーム" />

            <PageHeader
                title="ホーム"
                description="試験ごとの正答率と、復習が必要な問題の数です。"
                actions={
                    exams.length > 0 && (
                        <ButtonLink href="/stats" variant="secondary">
                            すべての試験の学習の記録
                        </ButtonLink>
                    )
                }
            />

            {exams.length === 0 ? (
                <Card className="flex flex-col items-start gap-3">
                    <p>まだ試験がありません。問題集ファイルを取り込むと、ここに試験が表示されます。</p>
                    <ButtonLink href="/question-imports/create">問題を取り込む</ButtonLink>
                </Card>
            ) : (
                exams.map((exam) => <ExamCard key={exam.id} exam={exam} />)
            )}
        </AppLayout>
    );
}

function ExamCard({ exam }: { exam: ExamSummary }) {
    const categoryIds = exam.categories.filter((c) => c.questions_count > 0).map((c) => c.id);
    const start = (mode: 'review' | 'weak') => ({ exam_id: exam.id, category_ids: categoryIds, count: 10, mode });

    return (
        <Card className="flex flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-6">
                <h2 className="text-lg font-bold">{exam.name}</h2>
                <dl className="flex gap-8 text-right">
                    <Stat label="問題数" value={`${exam.questions_count}`} />
                    <Stat label="正答率" value={percent(exam.answered, exam.correct)} />
                    <Stat
                        label="復習待ち"
                        value={`${exam.review_count}`}
                        tone={exam.review_count > 0 ? 'caution' : undefined}
                    />
                </dl>
            </div>

            <div className="grid gap-6 border-y border-rule py-5 md:grid-cols-2">
                <section className="flex flex-col gap-2">
                    <h3 className="flex items-baseline justify-between text-sm">
                        <span className="font-medium">直近 30 日の解答数</span>
                        <span className="text-ink-muted tabular-nums">
                            合計 {exam.recent_days.reduce((sum, d) => sum + d.answered, 0)} 問
                        </span>
                    </h3>
                    <ActivityChart days={exam.recent_days} />
                </section>
                <section className="flex flex-col gap-3">
                    <h3 className="text-sm font-medium">習熟度</h3>
                    <MasteryBar mastery={exam.mastery} />
                </section>
            </div>

            <div className="flex flex-wrap gap-3">
                <ButtonLink
                    href="/practice"
                    method="post"
                    data={start('review')}
                    as="button"
                    disabled={exam.review_count === 0}
                >
                    復習する（{exam.review_count} 問）
                </ButtonLink>
                <ButtonLink
                    href="/practice"
                    method="post"
                    data={start('weak')}
                    as="button"
                    variant="secondary"
                    disabled={categoryIds.length === 0}
                >
                    苦手を優先して 10 問
                </ButtonLink>
                <ButtonLink href={`/practice/create?exam_id=${exam.id}`} variant="ghost">
                    分野を選んで解く
                </ButtonLink>
                <ButtonLink href={`/exams/${exam.id}/questions`} variant="ghost" className="ml-auto">
                    問題の一覧
                </ButtonLink>
                <ButtonLink href={`/exams/${exam.id}/stats`} variant="ghost">
                    学習の記録を見る
                </ButtonLink>
            </div>

            <table className="w-full text-left text-sm">
                <thead className="border-b border-rule text-ink-muted">
                    <tr>
                        <th className="py-2 pr-4 font-medium">分野</th>
                        <th className="py-2 pr-4 text-right font-medium">問題数</th>
                        <th className="py-2 pr-4 text-right font-medium">解答</th>
                        <th className="w-1/3 py-2 pr-4 font-medium">正答率</th>
                        <th className="py-2 text-right font-medium">復習待ち</th>
                    </tr>
                </thead>
                <tbody>
                    {exam.categories.map((c) => (
                        <tr key={c.id} className="border-b border-rule last:border-0">
                            <td className="py-2.5 pr-4">{c.name}</td>
                            <td className="py-2.5 pr-4 text-right tabular-nums">{c.questions_count}</td>
                            <td className="py-2.5 pr-4 text-right tabular-nums">{c.answered}</td>
                            <td className="py-2.5 pr-4">
                                <AccuracyBar accuracy={c.accuracy} />
                            </td>
                            <td className="py-2.5 text-right tabular-nums">
                                {c.review_count > 0 ? (
                                    <span className="font-bold text-caution">{c.review_count}</span>
                                ) : (
                                    <span className="text-ink-faint">0</span>
                                )}
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </Card>
    );
}

function Stat({ label, value, tone }: { label: string; value: string; tone?: 'caution' }) {
    return (
        <div className="flex flex-col">
            <dt className="text-xs text-ink-muted">{label}</dt>
            <dd className={`text-xl font-bold tabular-nums ${tone === 'caution' ? 'text-caution' : ''}`}>{value}</dd>
        </div>
    );
}

function AccuracyBar({ accuracy }: { accuracy: number | null }) {
    if (accuracy === null) return <span className="text-ink-faint">まだ解いていません</span>;
    const value = Math.round(accuracy * 100);

    return (
        <div className="flex items-center gap-2">
            <div className="h-1.5 grow rounded-full bg-paper" aria-hidden="true">
                <div
                    className={`h-1.5 rounded-full ${value < 60 ? 'bg-caution' : 'bg-correct'}`}
                    style={{ width: `${value}%` }}
                />
            </div>
            <span className="w-10 text-right tabular-nums">{value}%</span>
        </div>
    );
}

function percent(answered: number, correct: number) {
    return answered === 0 ? '—' : `${Math.round((correct / answered) * 100)}%`;
}
