import { Head, Link } from '@inertiajs/react';

import { ButtonLink } from '../components/Button';
import Card from '../components/Card';
import type { DayStat } from '../components/charts/ActivityChart';
import { MasteryLegend, MasterySegments, type Mastery } from '../components/charts/MasteryBar';
import type { WeekStat } from '../components/charts/WeeklyAccuracyChart';
import PageHeader from '../components/PageHeader';
import StudyTimeline, { percent } from '../components/StudyTimeline';
import AppLayout from '../layouts/AppLayout';

interface ExamStat extends Mastery {
    id: number;
    name: string;
    answered: number;
    correct: number;
    accuracy: number | null;
}

interface Props {
    stats: { days: DayStat[]; weeks: WeekStat[]; exams: ExamStat[] };
}

export default function Stats({ stats }: Props) {
    return (
        <AppLayout>
            <Head title="学習の記録" />

            <PageHeader title="学習の記録" description="すべての試験をまとめた記録です。" />

            <StudyTimeline days={stats.days} weeks={stats.weeks} />

            <Card padded={false} className="overflow-hidden">
                <div className="flex flex-wrap items-center justify-between gap-3 px-6 pt-5 pb-3">
                    <h2 className="font-bold">試験ごとの内訳</h2>
                    {stats.exams.length > 0 && <MasteryLegend />}
                </div>
                {stats.exams.length === 0 ? (
                    <div className="mx-6 mb-6 flex flex-col items-start gap-3 text-sm text-ink-muted">
                        <p>まだ試験がありません。問題集ファイルを取り込むと、ここに試験ごとの記録が表示されます。</p>
                        <ButtonLink href="/question-imports/create">問題を取り込む</ButtonLink>
                    </div>
                ) : (
                    <table className="w-full text-left text-sm">
                        <thead className="border-y border-rule bg-paper whitespace-nowrap text-ink-muted">
                            <tr>
                                <th className="py-2 pr-4 pl-6 font-medium">試験</th>
                                <th className="w-1/3 py-2 pr-4 font-medium">習熟度</th>
                                <th className="py-2 pr-4 text-right font-medium">解答数</th>
                                <th className="py-2 pr-6 text-right font-medium">正答率</th>
                            </tr>
                        </thead>
                        <tbody>
                            {stats.exams.map((e) => (
                                <tr key={e.id} className="border-b border-rule last:border-0">
                                    <td className="py-3 pr-4 pl-6">
                                        <Link href={`/exams/${e.id}/stats`} className="text-accent hover:underline">
                                            {e.name}
                                        </Link>
                                    </td>
                                    <td className="py-3 pr-4">
                                        {e.mastered + e.review + e.unanswered > 0 ? (
                                            <MasterySegments mastery={e} className="h-2.5" />
                                        ) : (
                                            <span className="text-ink-faint">問題がありません</span>
                                        )}
                                    </td>
                                    <td className="py-3 pr-4 text-right tabular-nums">{e.answered}</td>
                                    <td className="py-3 pr-6 text-right whitespace-nowrap tabular-nums">
                                        {e.accuracy === null ? (
                                            <span className="text-ink-faint">まだ解いていません</span>
                                        ) : (
                                            <>
                                                <span className="font-medium">{percent(e.accuracy)}</span>
                                                <span className="text-ink-faint">
                                                    {' '}
                                                    （{e.correct}/{e.answered}）
                                                </span>
                                            </>
                                        )}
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
