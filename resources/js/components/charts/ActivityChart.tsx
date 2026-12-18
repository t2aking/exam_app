import { Bar, BarChart, Tooltip, XAxis, YAxis } from 'recharts';

export interface DayStat {
    date: string;
    answered: number;
    correct: number;
}

// 日ごとの解答数の棒グラフ（1 系列なので凡例は付けず、見出しで内容を示す）
export default function ActivityChart({ days, height = 96 }: { days: DayStat[]; height?: number }) {
    const max = Math.max(1, ...days.map((d) => d.answered));
    const first = days[0]?.date;
    const last = days[days.length - 1]?.date;

    if (days.every((d) => d.answered === 0)) {
        return (
            <div
                className="flex items-center justify-center rounded-sm border border-dashed border-rule text-sm text-ink-faint"
                style={{ height }}
            >
                まだ解答がありません
            </div>
        );
    }

    return (
        <div className="flex flex-col gap-1">
            <BarChart
                responsive
                style={{ width: '100%', height }}
                data={days}
                margin={{ top: 4, right: 0, bottom: 0, left: 0 }}
                barCategoryGap={2}
                accessibilityLayer
            >
                <XAxis
                    dataKey="date"
                    tick={false}
                    tickLine={false}
                    axisLine={{ stroke: 'var(--color-rule)' }}
                    height={1}
                />
                <YAxis hide domain={[0, max]} />
                <Tooltip
                    cursor={{ fill: 'var(--color-accent-soft)' }}
                    content={({ active, payload }) => {
                        const day = payload?.[0]?.payload as DayStat | undefined;
                        if (!active || !day) return null;

                        return (
                            <div className="rounded-md border border-rule bg-surface px-3 py-2 text-xs shadow-sm">
                                <p className="font-medium">{longDate(day.date)}</p>
                                <p className="text-ink-muted tabular-nums">
                                    {day.answered === 0
                                        ? '解答なし'
                                        : `${day.answered} 問解答（正解 ${day.correct} 問）`}
                                </p>
                            </div>
                        );
                    }}
                />
                <Bar dataKey="answered" name="解答数" fill="var(--color-chart)" radius={[4, 4, 0, 0]} maxBarSize={24} />
            </BarChart>
            {first && last && (
                <div className="flex justify-between text-xs text-ink-faint tabular-nums">
                    <span>{shortDate(first)}</span>
                    <span>{shortDate(last)}</span>
                </div>
            )}
        </div>
    );
}

function shortDate(date: string) {
    const [, month, day] = date.split('-').map(Number);

    return `${month}/${day}`;
}

function longDate(date: string) {
    const d = new Date(`${date}T00:00:00`);

    return `${d.getMonth() + 1}月${d.getDate()}日（${'日月火水木金土'[d.getDay()]}）`;
}
