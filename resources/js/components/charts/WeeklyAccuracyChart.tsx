import { CartesianGrid, Line, LineChart, Tooltip, XAxis, YAxis } from 'recharts';

export interface WeekStat {
    start: string;
    answered: number;
    correct: number;
    accuracy: number | null;
}

// 週ごとの正答率の折れ線。解答のない週は線を切る（0% と区別するため）
export default function WeeklyAccuracyChart({ weeks }: { weeks: WeekStat[] }) {
    const data = weeks.map((w) => ({ ...w, percent: w.accuracy === null ? null : Math.round(w.accuracy * 100) }));

    return (
        <LineChart
            responsive
            style={{ width: '100%', height: 220 }}
            data={data}
            margin={{ top: 8, right: 16, bottom: 0, left: 0 }}
            accessibilityLayer
        >
            <CartesianGrid vertical={false} stroke="var(--color-rule)" />
            <XAxis
                dataKey="start"
                tickFormatter={shortDate}
                tickLine={false}
                axisLine={{ stroke: 'var(--color-rule)' }}
                tick={{ fill: 'var(--color-ink-muted)', fontSize: 12 }}
                interval="preserveStartEnd"
            />
            <YAxis
                domain={[0, 100]}
                ticks={[0, 25, 50, 75, 100]}
                tickFormatter={(v: number) => `${v}%`}
                tickLine={false}
                axisLine={false}
                tick={{ fill: 'var(--color-ink-muted)', fontSize: 12 }}
                width={44}
            />
            <Tooltip
                cursor={{ stroke: 'var(--color-rule-strong)' }}
                content={({ active, payload }) => {
                    const week = payload?.[0]?.payload as WeekStat | undefined;
                    if (!active || !week) return null;

                    return (
                        <div className="rounded-md border border-rule bg-surface px-3 py-2 text-xs shadow-sm">
                            <p className="font-medium">{shortDate(week.start)} からの週</p>
                            <p className="text-ink-muted tabular-nums">
                                {week.accuracy === null
                                    ? '解答なし'
                                    : `正答率 ${Math.round(week.accuracy * 100)}%（${week.answered} 問中 ${week.correct} 問）`}
                            </p>
                        </div>
                    );
                }}
            />
            <Line
                type="linear"
                dataKey="percent"
                name="正答率"
                stroke="var(--color-chart)"
                strokeWidth={2}
                dot={{ r: 4, fill: 'var(--color-chart)', stroke: 'var(--color-surface)', strokeWidth: 2 }}
                activeDot={{ r: 5, fill: 'var(--color-chart)', stroke: 'var(--color-surface)', strokeWidth: 2 }}
                connectNulls={false}
                isAnimationActive={false}
            />
        </LineChart>
    );
}

export function shortDate(date: string) {
    const [, month, day] = date.split('-').map(Number);

    return `${month}/${day}`;
}
