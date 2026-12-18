import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '../../layouts/AppLayout';

interface Category {
    id: number;
    name: string;
    questions_count: number;
    review_count: number;
}

interface Exam {
    id: number;
    name: string;
    categories: Category[];
}

const counts = [
    { value: 10, label: '10 問' },
    { value: 20, label: '20 問' },
    { value: 0, label: '全部' },
];

interface Selected {
    exam_id: number;
    mode: string;
}

export default function Create({ exams, selected }: { exams: Exam[]; selected: Selected }) {
    const [examId, setExamId] = useState(
        exams.find((e) => e.id === selected.exam_id)?.id ?? exams.find((e) => total(e) > 0)?.id ?? exams[0]?.id,
    );
    const exam = exams.find((e) => e.id === examId);
    const [mode, setMode] = useState<'category' | 'review' | 'weak'>(
        selected.mode === 'review' || selected.mode === 'weak' ? selected.mode : 'category',
    );
    const reviews = exam ? reviewTotal(exam) : 0;

    return (
        <AppLayout>
            <Head title="問題を解く" />

            <main className="mx-auto flex max-w-4xl flex-col gap-8 px-6 py-10">
                <h1 className="text-2xl font-semibold">問題を解く</h1>

                {exams.length === 0 ? (
                    <p className="text-sm text-gray-600">
                        まだ問題がありません。
                        <Link href="/question-imports/create" className="underline">
                            問題を取り込む
                        </Link>
                        と始められます。
                    </p>
                ) : (
                    <Form action="/practice" method="post" className="flex flex-col gap-6">
                        {({ errors, processing }) => (
                            <>
                                <fieldset className="flex flex-col gap-2">
                                    <legend className="mb-2 text-sm font-medium">試験</legend>
                                    {exams.map((e) => (
                                        <label key={e.id} className="flex items-center gap-2 text-sm">
                                            <input
                                                type="radio"
                                                name="exam_id"
                                                value={e.id}
                                                checked={e.id === examId}
                                                onChange={() => {
                                                    setExamId(e.id);
                                                    setMode('category');
                                                }}
                                            />
                                            {e.name}
                                            <span className="text-gray-500 tabular-nums">（{total(e)} 問）</span>
                                        </label>
                                    ))}
                                    {errors.exam_id && <p className="text-sm text-red-700">{errors.exam_id}</p>}
                                </fieldset>

                                <fieldset className="flex flex-col gap-2">
                                    <legend className="mb-2 text-sm font-medium">出題のしかた</legend>
                                    <label className="flex items-center gap-2 text-sm">
                                        <input
                                            type="radio"
                                            name="mode"
                                            value="category"
                                            checked={mode === 'category'}
                                            onChange={() => setMode('category')}
                                        />
                                        選んだ分野から出題
                                    </label>
                                    <label className="flex items-center gap-2 text-sm">
                                        <input
                                            type="radio"
                                            name="mode"
                                            value="review"
                                            checked={mode === 'review'}
                                            onChange={() => setMode('review')}
                                            disabled={reviews === 0}
                                        />
                                        復習（間違えた問題）
                                        <span className="text-gray-500 tabular-nums">（{reviews} 問）</span>
                                    </label>
                                    <label className="flex items-center gap-2 text-sm">
                                        <input
                                            type="radio"
                                            name="mode"
                                            value="weak"
                                            checked={mode === 'weak'}
                                            onChange={() => setMode('weak')}
                                        />
                                        苦手を優先して出題
                                    </label>
                                    <p className="text-xs text-gray-500">
                                        {mode === 'weak'
                                            ? '正答率の低い分野の問題、最後に間違えた問題、まだ解いていない問題ほど出やすくなります。'
                                            : '間違えた問題は、そのあと 2 回続けて正解するまで復習の対象に残ります。'}
                                    </p>
                                    {errors.mode && <p className="text-sm text-red-700">{errors.mode}</p>}
                                </fieldset>

                                {exam && (
                                    <fieldset key={exam.id} className="flex flex-col gap-2">
                                        <legend className="mb-2 text-sm font-medium">分野</legend>
                                        {exam.categories.map((c) => (
                                            <label key={c.id} className="flex items-center gap-2 text-sm">
                                                <input
                                                    type="checkbox"
                                                    name="category_ids[]"
                                                    value={c.id}
                                                    defaultChecked={c.questions_count > 0}
                                                    disabled={c.questions_count === 0}
                                                />
                                                {c.name}
                                                <span className="text-gray-500 tabular-nums">
                                                    （{c.questions_count} 問
                                                    {c.review_count > 0 && ` ・ 復習 ${c.review_count} 問`}）
                                                </span>
                                            </label>
                                        ))}
                                        {errors.category_ids && (
                                            <p className="text-sm text-red-700">{errors.category_ids}</p>
                                        )}
                                    </fieldset>
                                )}

                                <fieldset className="flex flex-col gap-2">
                                    <legend className="mb-2 text-sm font-medium">出題数</legend>
                                    <div className="flex gap-4">
                                        {counts.map((c) => (
                                            <label key={c.value} className="flex items-center gap-2 text-sm">
                                                <input
                                                    type="radio"
                                                    name="count"
                                                    value={c.value}
                                                    defaultChecked={c.value === 10}
                                                />
                                                {c.label}
                                            </label>
                                        ))}
                                    </div>
                                    {errors.count && <p className="text-sm text-red-700">{errors.count}</p>}
                                </fieldset>

                                <div>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-gray-900 px-5 py-2 text-sm text-white hover:bg-gray-700 disabled:opacity-50"
                                    >
                                        始める
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                )}
            </main>
        </AppLayout>
    );
}

function total(exam: Exam) {
    return exam.categories.reduce((sum, c) => sum + c.questions_count, 0);
}

function reviewTotal(exam: Exam) {
    return exam.categories.reduce((sum, c) => sum + c.review_count, 0);
}
