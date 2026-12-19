import { Head } from '@inertiajs/react';

import { ButtonLink } from '../../components/Button';
import Card from '../../components/Card';
import type { DayStat } from '../../components/charts/ActivityChart';
import CalendarHeatmap from '../../components/charts/CalendarHeatmap';
import { MasteryLegend, MasterySegments, type Mastery } from '../../components/charts/MasteryBar';
import WeeklyAccuracyChart, { shortDate, type WeekStat } from '../../components/charts/WeeklyAccuracyChart';
import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';

interface CategoryStat extends Mastery {
    id: number;
    name: string;
    answered: number;
    correct: number;
    accuracy: number | null;
}

interface Props {
    exam: { id: number; name: string };
    stats: { days: DayStat[]; weeks: WeekStat[]; categories: CategoryStat[] };
}

export default function Stats({ exam, stats }: Props) {
    const studiedDays = stats.days.filter((d) => d.answered > 0).length;
    const totalAnswered = stats.days.reduce((sum, d) => sum + d.answered, 0);

    return (
        <AppLayout>
            <Head title={`学習の記録 - ${exam.name}`} />

            <PageHeader
                title="学習の記録"
                description={exam.name}
                actions={
                    <>
                        <ButtonLink href={`/exams/${exam.id}/questions`} variant="secondary">
                            問題の一覧
                        </ButtonLink>
                        <ButtonLink href="/" variant="secondary">
                            ホームに戻る
                        </ButtonLink>
                    </>
                }
            />

            <dl className="grid grid-cols-3 gap-4">
                <Figure label="この 1 年の解答数" value={`${totalAnswered} 問`} />
                <Figure label="勉強した日数" value={`${studiedDays} 日`} />
                <Figure label="今日まで続けて勉強した日数" value={`${streak(stats.days)} 日`} />
            </dl>

            <Card className="flex flex-col gap-4">
                <h2 className="font-bold">日ごとの解答数（直近 1 年）</h2>
                <CalendarHeatmap days={stats.days} />
            </Card>

            <Card className="flex flex-col gap-4">
                <h2 className="font-bold">週ごとの正答率（直近 12 週）</h2>
                {stats.weeks.every((w) => w.accuracy === null) ? (
                    <Empty>この 12 週はまだ解答がありません</Empty>
                ) : (
                    <WeeklyAccuracyChart weeks={stats.weeks} />
                )}
                <details className="text-sm">
                    <summary className="cursor-pointer text-ink-muted hover:text-ink">表で見る</summary>
                    <table className="mt-2 w-full text-left">
                        <thead className="border-b border-rule text-ink-muted">
                            <tr>
                                <th className="py-1.5 font-medium">週（月曜から）</th>
                                <th className="py-1.5 text-right font-medium">解答数</th>
                                <th className="py-1.5 text-right font-medium">正解数</th>
                                <th className="py-1.5 text-right font-medium">正答率</th>
                            </tr>
                        </thead>
                        <tbody>
                            {stats.weeks.map((w) => (
                                <tr key={w.start} className="border-b border-rule last:border-0">
                                    <td className="py-1.5 tabular-nums">{shortDate(w.start)}</td>
                                    <td className="py-1.5 text-right tabular-nums">{w.answered}</td>
                                    <td className="py-1.5 text-right tabular-nums">{w.correct}</td>
                                    <td className="py-1.5 text-right tabular-nums">{percent(w.accuracy)}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </details>
            </Card>

            <Card className="flex flex-col gap-4">
                <div className="flex flex-col gap-1">
                    <h2 className="font-bold">分野別の正答率</h2>
                    <p className="text-sm text-ink-muted">正答率の低い（苦手な）順に並べています。</p>
                </div>
                <ul className="flex flex-col gap-3">
                    {byWeakness(stats.categories).map((c) => (
                        <li key={c.id} className="grid grid-cols-[minmax(0,14rem)_1fr_auto] items-center gap-4 text-sm">
                            <span className="truncate" title={c.name}>
                                {c.name}
                            </span>
                            <div className="h-2.5 rounded-sm bg-heat-0" aria-hidden="true">
                                {c.accuracy !== null && (
                                    <div
                                        className="h-2.5 rounded-sm bg-chart"
                                        style={{ width: `${Math.round(c.accuracy * 100)}%` }}
                                    />
                                )}
                            </div>
                            <span className="text-right whitespace-nowrap tabular-nums">
                                {c.accuracy === null ? (
                                    <span className="text-ink-faint">まだ解いていません</span>
                                ) : (
                                    <>
                                        <span className="font-medium">{percent(c.accuracy)}</span>
                                        <span className="text-ink-faint">
                                            {' '}
                                            （{c.correct}/{c.answered}）
                                        </span>
                                    </>
                                )}
                            </span>
                        </li>
                    ))}
                </ul>
            </Card>

            <Card className="flex flex-col gap-4">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <h2 className="font-bold">分野ごとの習熟度</h2>
                    <MasteryLegend />
                </div>
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-rule text-ink-muted">
                        <tr>
                            <th className="py-2 pr-4 font-medium">分野</th>
                            <th className="w-2/5 py-2 pr-4 font-medium">内訳</th>
                            <th className="py-2 pr-4 text-right font-medium">正解済み</th>
                            <th className="py-2 pr-4 text-right font-medium">復習待ち</th>
                            <th className="py-2 text-right font-medium">未解答</th>
                        </tr>
                    </thead>
                    <tbody>
                        {stats.categories.map((c) => (
                            <tr key={c.id} className="border-b border-rule last:border-0">
                                <td className="py-2.5 pr-4">{c.name}</td>
                                <td className="py-2.5 pr-4">
                                    {c.mastered + c.review + c.unanswered > 0 ? (
                                        <MasterySegments mastery={c} className="h-2.5" />
                                    ) : (
                                        <span className="text-ink-faint">問題がありません</span>
                                    )}
                                </td>
                                <td className="py-2.5 pr-4 text-right tabular-nums">{c.mastered}</td>
                                <td className="py-2.5 pr-4 text-right tabular-nums">{c.review}</td>
                                <td className="py-2.5 text-right tabular-nums">{c.unanswered}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </Card>
        </AppLayout>
    );
}

function Figure({ label, value }: { label: string; value: string }) {
    return (
        <div className="flex flex-col rounded-md border border-rule bg-surface px-5 py-4">
            <dt className="text-sm text-ink-muted">{label}</dt>
            <dd className="text-xl font-bold tabular-nums">{value}</dd>
        </div>
    );
}

function Empty({ children }: { children: string }) {
    return (
        <div className="flex h-32 items-center justify-center rounded-sm border border-dashed border-rule text-sm text-ink-faint">
            {children}
        </div>
    );
}

// 今日（まだ解いていなければ昨日）からさかのぼって、続けて解答した日数
function streak(days: DayStat[]) {
    let i = days.length - 1;
    if (i >= 0 && days[i].answered === 0) i--;
    let count = 0;
    while (i >= 0 && days[i].answered > 0) {
        count++;
        i--;
    }

    return count;
}

function byWeakness(categories: CategoryStat[]) {
    return [...categories].sort((a, b) => {
        if (a.accuracy === null) return 1;
        if (b.accuracy === null) return -1;

        return a.accuracy - b.accuracy;
    });
}

function percent(accuracy: number | null) {
    return accuracy === null ? '—' : `${Math.round(accuracy * 100)}%`;
}
