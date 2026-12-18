import { Head, Link } from '@inertiajs/react';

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
    categories: CategorySummary[];
}

export default function Home({ exams }: { exams: ExamSummary[] }) {
    return (
        <AppLayout>
            <Head title="ホーム" />

            <main className="mx-auto flex max-w-4xl flex-col gap-8 px-6 py-10">
                <h1 className="text-2xl font-semibold">ホーム</h1>

                {exams.length === 0 ? (
                    <p className="text-sm text-gray-600">
                        まだ試験がありません。
                        <Link href="/question-imports/create" className="underline">
                            問題を取り込む
                        </Link>
                        と始められます。
                    </p>
                ) : (
                    exams.map((exam) => <ExamCard key={exam.id} exam={exam} />)
                )}
            </main>
        </AppLayout>
    );
}

function ExamCard({ exam }: { exam: ExamSummary }) {
    const categoryIds = exam.categories.filter((c) => c.questions_count > 0).map((c) => c.id);
    const start = (mode: 'review' | 'weak') => ({ exam_id: exam.id, category_ids: categoryIds, count: 10, mode });

    return (
        <section className="flex flex-col gap-4 rounded-lg border border-gray-200 p-6">
            <header className="flex flex-wrap items-baseline justify-between gap-2">
                <h2 className="text-lg font-semibold">{exam.name}</h2>
                <p className="text-sm text-gray-600 tabular-nums">
                    {exam.questions_count} 問 ・ 正答率 {percent(exam.answered, exam.correct)} ・ 復習待ち{' '}
                    {exam.review_count} 問
                </p>
            </header>

            <div className="flex flex-wrap gap-3">
                <Link
                    href={`/practice/create?exam_id=${exam.id}`}
                    className="rounded-md border border-gray-300 px-4 py-1.5 text-sm hover:bg-gray-50"
                >
                    分野を選んで解く
                </Link>
                <Link
                    href="/practice"
                    method="post"
                    data={start('review')}
                    as="button"
                    disabled={exam.review_count === 0}
                    className="rounded-md bg-gray-900 px-4 py-1.5 text-sm text-white hover:bg-gray-700 disabled:opacity-40"
                >
                    復習する（{exam.review_count} 問）
                </Link>
                <Link
                    href="/practice"
                    method="post"
                    data={start('weak')}
                    as="button"
                    disabled={categoryIds.length === 0}
                    className="rounded-md border border-gray-300 px-4 py-1.5 text-sm hover:bg-gray-50 disabled:opacity-40"
                >
                    苦手を優先して 10 問
                </Link>
            </div>

            <table className="w-full text-left text-sm">
                <thead className="border-b border-gray-200 text-gray-600">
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
                        <tr key={c.id} className="border-b border-gray-100">
                            <td className="py-2 pr-4">{c.name}</td>
                            <td className="py-2 pr-4 text-right tabular-nums">{c.questions_count}</td>
                            <td className="py-2 pr-4 text-right tabular-nums">{c.answered}</td>
                            <td className="py-2 pr-4">
                                <AccuracyBar accuracy={c.accuracy} />
                            </td>
                            <td className="py-2 text-right tabular-nums">
                                {c.review_count > 0 ? (
                                    <span className="font-medium text-amber-800">{c.review_count}</span>
                                ) : (
                                    <span className="text-gray-400">0</span>
                                )}
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </section>
    );
}

function AccuracyBar({ accuracy }: { accuracy: number | null }) {
    if (accuracy === null) return <span className="text-gray-400">まだ解いていません</span>;
    const value = Math.round(accuracy * 100);

    return (
        <div className="flex items-center gap-2">
            <div className="h-2 grow rounded-full bg-gray-100" aria-hidden="true">
                <div
                    className={`h-2 rounded-full ${value < 60 ? 'bg-amber-500' : 'bg-green-600'}`}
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
