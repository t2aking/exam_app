import type { DayStat } from './charts/ActivityChart';
import CalendarHeatmap from './charts/CalendarHeatmap';
import WeeklyAccuracyChart, { shortDate, type WeekStat } from './charts/WeeklyAccuracyChart';
import Card from './Card';

// 「学習の記録」の数字・日ごとの解答数・週ごとの正答率。試験ごとのページと全体のページで使う
export default function StudyTimeline({ days, weeks }: { days: DayStat[]; weeks: WeekStat[] }) {
    const studiedDays = days.filter((d) => d.answered > 0).length;
    const totalAnswered = days.reduce((sum, d) => sum + d.answered, 0);

    return (
        <>
            <dl className="grid grid-cols-3 gap-4">
                <Figure label="この 1 年の解答数" value={`${totalAnswered} 問`} />
                <Figure label="勉強した日数" value={`${studiedDays} 日`} />
                <Figure label="今日まで続けて勉強した日数" value={`${streak(days)} 日`} />
            </dl>

            <Card className="flex flex-col gap-4">
                <h2 className="font-bold">日ごとの解答数（直近 1 年）</h2>
                <CalendarHeatmap days={days} />
            </Card>

            <Card className="flex flex-col gap-4">
                <h2 className="font-bold">週ごとの正答率（直近 12 週）</h2>
                {weeks.every((w) => w.accuracy === null) ? (
                    <Empty>この 12 週はまだ解答がありません</Empty>
                ) : (
                    <WeeklyAccuracyChart weeks={weeks} />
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
                            {weeks.map((w) => (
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
        </>
    );
}

function Empty({ children }: { children: string }) {
    return (
        <div className="flex h-32 items-center justify-center rounded-sm border border-dashed border-rule text-sm text-ink-faint">
            {children}
        </div>
    );
}

export function percent(accuracy: number | null) {
    return accuracy === null ? '—' : `${Math.round(accuracy * 100)}%`;
}

function Figure({ label, value }: { label: string; value: string }) {
    return (
        <div className="flex flex-col rounded-md border border-rule bg-surface px-5 py-4">
            <dt className="text-sm text-ink-muted">{label}</dt>
            <dd className="text-xl font-bold tabular-nums">{value}</dd>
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
