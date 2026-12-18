import { Head, Link, useHttp } from '@inertiajs/react';
import { useCallback, useEffect, useState } from 'react';

import Markdown from '../../components/Markdown';
import AppLayout from '../../layouts/AppLayout';

interface Choice {
    key: string;
    body: string;
}

interface Question {
    id: number;
    category: string;
    format: 'single' | 'multiple';
    body: string;
    choices: Choice[];
}

interface ChoiceReview {
    key: string;
    correct: boolean;
    explanation: string | null;
}

interface AnswerResult {
    correct: boolean;
    correct_keys: string[];
    explanation: string | null;
    choices: ChoiceReview[];
}

interface Outcome {
    category: string;
    correct: boolean;
}

interface Props {
    exam: string;
    mode: 'category' | 'review' | 'weak';
    questions: Question[];
}

export default function Show({ exam, mode, questions }: Props) {
    const [index, setIndex] = useState(0);
    const [selected, setSelected] = useState<string[]>([]);
    const [result, setResult] = useState<AnswerResult | null>(null);
    const [outcomes, setOutcomes] = useState<Outcome[]>([]);
    const [failed, setFailed] = useState(false);
    const http = useHttp<{ question_id: number; choice_keys: string[] }, AnswerResult>({
        question_id: 0,
        choice_keys: [],
    });

    const question = questions[index];
    const finished = outcomes.length === questions.length && result === null;

    const toggle = useCallback(
        (key: string) => {
            if (result) return;
            setSelected((current) => {
                if (question.format === 'single') return [key];

                return current.includes(key) ? current.filter((k) => k !== key) : [...current, key];
            });
        },
        [question, result],
    );

    const answer = useCallback(async () => {
        if (result || selected.length === 0 || http.processing) return;
        setFailed(false);
        http.transform(() => ({ question_id: question.id, choice_keys: selected }));
        try {
            const response = await http.post('/practice/answers');
            setResult(response);
            setOutcomes((current) => [...current, { category: question.category, correct: response.correct }]);
        } catch {
            setFailed(true);
        }
    }, [http, question, result, selected]);

    const next = useCallback(() => {
        if (!result) return;
        setResult(null);
        setSelected([]);
        if (index + 1 < questions.length) setIndex(index + 1);
    }, [index, questions.length, result]);

    useEffect(() => {
        function onKeyDown(event: KeyboardEvent) {
            if (finished || event.altKey || event.ctrlKey || event.metaKey) return;

            const number = Number(event.key);
            if (Number.isInteger(number) && number >= 1 && number <= question.choices.length) {
                event.preventDefault();
                toggle(question.choices[number - 1].key);
            } else if (event.key === 'Enter') {
                event.preventDefault();
                if (result) next();
                else void answer();
            }
        }

        window.addEventListener('keydown', onKeyDown);

        return () => window.removeEventListener('keydown', onKeyDown);
    }, [answer, finished, next, question, result, toggle]);

    if (finished) {
        return <Summary exam={exam} outcomes={outcomes} />;
    }

    const review = (key: string) => result?.choices.find((c) => c.key === key);
    const isLast = index + 1 === questions.length;

    return (
        <AppLayout>
            <Head title={`問 ${index + 1} / ${questions.length}`} />

            <main className="mx-auto flex max-w-3xl flex-col gap-6 px-6 py-8">
                <header className="flex items-baseline justify-between gap-4 text-sm text-gray-600">
                    <span>
                        {mode !== 'category' && (
                            <span className="mr-2 rounded bg-amber-100 px-1.5 py-0.5 text-xs text-amber-900">
                                {mode === 'review' ? '復習' : '苦手優先'}
                            </span>
                        )}
                        {exam} ・ {question.category}
                    </span>
                    <span className="tabular-nums">
                        問 {index + 1} / {questions.length}
                    </span>
                </header>

                <Markdown>{question.body}</Markdown>

                {question.format === 'multiple' && (
                    <p className="text-sm text-gray-600">当てはまるものをすべて選んでください。</p>
                )}

                <ul className="flex flex-col gap-2" role={question.format === 'single' ? 'radiogroup' : 'group'}>
                    {question.choices.map((choice, i) => {
                        const checked = selected.includes(choice.key);
                        const verdict = review(choice.key);

                        return (
                            <li key={choice.key}>
                                <button
                                    type="button"
                                    role={question.format === 'single' ? 'radio' : 'checkbox'}
                                    aria-checked={checked}
                                    disabled={result !== null}
                                    onClick={() => toggle(choice.key)}
                                    className={`flex w-full items-start gap-3 rounded-md border px-4 py-3 text-left ${choiceStyle(checked, verdict)}`}
                                >
                                    <kbd className="mt-0.5 rounded border border-gray-300 bg-white px-1.5 text-xs text-gray-600">
                                        {i + 1}
                                    </kbd>
                                    <div className="flex grow flex-col gap-1">
                                        <Markdown>{choice.body}</Markdown>
                                        {verdict?.explanation && (
                                            <Markdown className="text-gray-700">{verdict.explanation}</Markdown>
                                        )}
                                    </div>
                                    {verdict && (
                                        <span className="text-sm font-medium">
                                            {verdict.correct ? '正解' : checked ? '誤り' : ''}
                                        </span>
                                    )}
                                </button>
                            </li>
                        );
                    })}
                </ul>

                {failed && (
                    <p role="alert" className="text-sm text-red-700">
                        解答を送れませんでした。もう一度お試しください。
                    </p>
                )}

                {result ? (
                    <section className="flex flex-col gap-3" aria-live="polite">
                        <p className={`text-lg font-semibold ${result.correct ? 'text-green-700' : 'text-red-700'}`}>
                            {result.correct ? '✓ 正解' : '✗ 不正解'}
                        </p>
                        {result.explanation && (
                            <div className="rounded-md bg-gray-50 px-4 py-3">
                                <p className="mb-1 text-sm font-medium">解説</p>
                                <Markdown>{result.explanation}</Markdown>
                            </div>
                        )}
                        <div className="flex items-center justify-end gap-3">
                            <span className="text-xs text-gray-500">Enter</span>
                            <button
                                type="button"
                                onClick={next}
                                className="rounded-md bg-gray-900 px-5 py-2 text-sm text-white hover:bg-gray-700"
                            >
                                {isLast ? '結果を見る' : '次の問題 →'}
                            </button>
                        </div>
                    </section>
                ) : (
                    <div className="flex items-center justify-end gap-3">
                        <span className="text-xs text-gray-500">
                            1〜{question.choices.length} で選択 ・ Enter で回答
                        </span>
                        <button
                            type="button"
                            onClick={() => void answer()}
                            disabled={selected.length === 0 || http.processing}
                            className="rounded-md bg-gray-900 px-5 py-2 text-sm text-white hover:bg-gray-700 disabled:opacity-50"
                        >
                            回答する
                        </button>
                    </div>
                )}
            </main>
        </AppLayout>
    );
}

function choiceStyle(checked: boolean, verdict: ChoiceReview | undefined) {
    if (verdict?.correct) return 'border-green-500 bg-green-50';
    if (verdict && checked) return 'border-red-500 bg-red-50';
    if (checked) return 'border-gray-900 bg-gray-50';

    return 'border-gray-200 hover:border-gray-400';
}

function Summary({ exam, outcomes }: { exam: string; outcomes: Outcome[] }) {
    const correct = outcomes.filter((o) => o.correct).length;
    const categories = [...new Set(outcomes.map((o) => o.category))].map((name) => {
        const inCategory = outcomes.filter((o) => o.category === name);

        return { name, total: inCategory.length, correct: inCategory.filter((o) => o.correct).length };
    });

    return (
        <AppLayout>
            <Head title="結果" />

            <main className="mx-auto flex max-w-3xl flex-col gap-6 px-6 py-8">
                <p className="text-sm text-gray-600">{exam}</p>
                <h1 className="text-2xl font-semibold">
                    結果: <span className="tabular-nums">{correct}</span> / {outcomes.length} 問正解
                    <span className="ml-2 text-lg text-gray-600 tabular-nums">
                        （{Math.round((correct / outcomes.length) * 100)}%）
                    </span>
                </h1>

                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 text-gray-600">
                        <tr>
                            <th className="py-2 font-medium">分野</th>
                            <th className="py-2 text-right font-medium">正解 / 出題</th>
                            <th className="py-2 text-right font-medium">正答率</th>
                        </tr>
                    </thead>
                    <tbody>
                        {categories.map((c) => (
                            <tr key={c.name} className="border-b border-gray-100">
                                <td className="py-2">{c.name}</td>
                                <td className="py-2 text-right tabular-nums">
                                    {c.correct} / {c.total}
                                </td>
                                <td className="py-2 text-right tabular-nums">
                                    {Math.round((c.correct / c.total) * 100)}%
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>

                <div>
                    <Link
                        href="/practice/create"
                        className="inline-block rounded-md bg-gray-900 px-5 py-2 text-sm text-white hover:bg-gray-700"
                    >
                        もう一度解く
                    </Link>
                </div>
            </main>
        </AppLayout>
    );
}
