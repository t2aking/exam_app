import type { DayStat } from './ActivityChart';

const CELL = 11;
const GAP = 2;
const weekdays = ['月', '', '水', '', '金', '', ''];

// 1 年分の日ごとの解答数を、GitHub の草のようなカレンダーで表す。縦は月〜日、横は週
export default function CalendarHeatmap({ days }: { days: DayStat[] }) {
    if (days.length === 0) return null;

    const max = Math.max(1, ...days.map((d) => d.answered));
    const offset = mondayOffset(days[0].date);
    const cells: (DayStat | null)[] = [...Array<null>(offset).fill(null), ...days];
    const weeks = Math.ceil(cells.length / 7);
    const months = monthLabels(cells, weeks);

    return (
        <div className="flex flex-col gap-3">
            <div className="overflow-x-auto">
                <div className="inline-grid gap-x-2" style={{ gridTemplateColumns: 'auto auto' }}>
                    <span />
                    <div
                        className="grid text-xs text-ink-faint"
                        style={{ gridTemplateColumns: `repeat(${weeks}, ${CELL}px)`, columnGap: GAP }}
                    >
                        {months.map((m) => (
                            <span key={m.week} style={{ gridColumnStart: m.week + 1 }} className="whitespace-nowrap">
                                {m.label}
                            </span>
                        ))}
                    </div>
                    <div
                        className="grid text-right text-[10px] leading-none text-ink-faint"
                        style={{ gridTemplateRows: `repeat(7, ${CELL}px)`, rowGap: GAP }}
                    >
                        {weekdays.map((w, i) => (
                            <span key={i} className="flex items-center justify-end">
                                {w}
                            </span>
                        ))}
                    </div>
                    <div
                        className="grid grid-flow-col"
                        style={{
                            gridTemplateRows: `repeat(7, ${CELL}px)`,
                            gridAutoColumns: `${CELL}px`,
                            gap: GAP,
                        }}
                        role="img"
                        aria-label={summary(days)}
                    >
                        {cells.map((day, i) =>
                            day ? (
                                <span
                                    key={day.date}
                                    className="rounded-[2px]"
                                    style={{ backgroundColor: `var(--color-heat-${level(day.answered, max)})` }}
                                    title={`${longDate(day.date)}: ${
                                        day.answered === 0
                                            ? '解答なし'
                                            : `${day.answered} 問解答（正解 ${day.correct} 問）`
                                    }`}
                                />
                            ) : (
                                <span key={`blank-${i}`} />
                            ),
                        )}
                    </div>
                </div>
            </div>
            <div className="flex items-center gap-1.5 self-end text-xs text-ink-faint">
                <span>少ない</span>
                {[0, 1, 2, 3, 4].map((l) => (
                    <span
                        key={l}
                        className="rounded-[2px]"
                        style={{ width: CELL, height: CELL, backgroundColor: `var(--color-heat-${l})` }}
                        aria-hidden="true"
                    />
                ))}
                <span>多い</span>
            </div>
        </div>
    );
}

// 0: 解答なし、1〜4: その年の最大を 4 等分した段階
function level(answered: number, max: number) {
    if (answered === 0) return 0;

    return Math.min(4, Math.ceil((answered / max) * 4));
}

function mondayOffset(date: string) {
    return (new Date(`${date}T00:00:00`).getDay() + 6) % 7;
}

function monthLabels(cells: (DayStat | null)[], weeks: number) {
    const labels: { week: number; label: string }[] = [];
    let previous = -1;
    for (let week = 0; week < weeks; week++) {
        const first = cells.slice(week * 7, week * 7 + 7).find((c) => c !== null);
        if (!first) continue;
        const month = Number(first.date.slice(5, 7));
        if (month === previous) continue;
        previous = month;
        // ラベル同士が詰まらないよう、前のラベルから 3 週以上空いているときだけ出す
        if (week < weeks - 1 && (labels.length === 0 || week - labels[labels.length - 1].week >= 3)) {
            labels.push({ week, label: `${month}月` });
        }
    }

    return labels;
}

function longDate(date: string) {
    const d = new Date(`${date}T00:00:00`);

    return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日（${'日月火水木金土'[d.getDay()]}）`;
}

function summary(days: DayStat[]) {
    const studied = days.filter((d) => d.answered > 0).length;
    const total = days.reduce((sum, d) => sum + d.answered, 0);

    return `直近 ${days.length} 日のうち ${studied} 日解答し、合計 ${total} 問`;
}
