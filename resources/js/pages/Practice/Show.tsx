import { Head, useHttp } from '@inertiajs/react';
import { useCallback, useEffect, useState } from 'react';

import Badge from '../../components/Badge';
import BookmarkButton from '../../components/BookmarkButton';
import { Button, ButtonLink } from '../../components/Button';
import Card from '../../components/Card';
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
    bookmarked: boolean;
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
    id: number;
    body: string;
    category: string;
    correct: boolean;
}

interface Props {
    id: string;
    exam: string;
    mode: 'category' | 'review' | 'weak' | 'bookmarked' | 'retry';
    questions: Question[];
}

// 解き直しなどで新しい回が始まったら、問題番号や結果を最初から数え直す
export default function Show(props: Props) {
    return <Practice key={props.id} {...props} />;
}

function Practice({ exam, mode, questions }: Props) {
    const [index, setIndex] = useState(0);
    const [selected, setSelected] = useState<string[]>([]);
    const [result, setResult] = useState<AnswerResult | null>(null);
    const [outcomes, setOutcomes] = useState<Outcome[]>([]);
    const [failed, setFailed] = useState(false);
    const [bookmarks, setBookmarks] = useState<Record<number, boolean>>(() =>
        Object.fromEntries(questions.map((q) => [q.id, q.bookmarked])),
    );
    const bookmarkHttp = useHttp<Record<string, never>, { bookmarked: boolean }>({});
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
            setOutcomes((current) => [
                ...current,
                { id: question.id, body: question.body, category: question.category, correct: response.correct },
            ]);
        } catch {
            setFailed(true);
        }
    }, [http, question, result, selected]);

    const toggleBookmark = useCallback(async () => {
        if (bookmarkHttp.processing) return;
        const id = question.id;
        const marked = !bookmarks[id];
        setBookmarks((current) => ({ ...current, [id]: marked }));
        try {
            const url = `/questions/${id}/bookmark`;
            await (marked ? bookmarkHttp.post(url) : bookmarkHttp.delete(url));
        } catch {
            setBookmarks((current) => ({ ...current, [id]: !marked }));
        }
    }, [bookmarkHttp, bookmarks, question]);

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
            } else if (event.key === 'b' || event.key === 'B') {
                event.preventDefault();
                void toggleBookmark();
            } else if (event.key === 'Enter') {
                event.preventDefault();
                if (result) next();
                else void answer();
            }
        }

        window.addEventListener('keydown', onKeyDown);

        return () => window.removeEventListener('keydown', onKeyDown);
    }, [answer, finished, next, question, result, toggle, toggleBookmark]);

    if (finished) {
        return <Summary exam={exam} outcomes={outcomes} />;
    }

    const review = (key: string) => result?.choices.find((c) => c.key === key);
    const isLast = index + 1 === questions.length;

    return (
        <AppLayout width="narrow">
            <Head title={`問 ${index + 1} / ${questions.length}`} />

            <div className="flex flex-col gap-3">
                <div className="flex flex-wrap items-center justify-between gap-3 text-sm text-ink-muted">
                    <span className="flex items-center gap-2">
                        {mode !== 'category' && <Badge tone="caution">{modeLabels[mode]}</Badge>}
                        {exam}
                        <span aria-hidden="true">／</span>
                        {question.category}
                    </span>
                    <span className="flex items-center gap-4">
                        <BookmarkButton
                            marked={bookmarks[question.id]}
                            onClick={() => void toggleBookmark()}
                            title="B キーでも付け外しできます"
                        />
                        <span className="font-medium text-ink tabular-nums">
                            問 {index + 1} / {questions.length}
                        </span>
                    </span>
                </div>
                <div
                    className="h-1 rounded-full bg-rule"
                    role="progressbar"
                    aria-label="進み具合"
                    aria-valuemin={0}
                    aria-valuemax={questions.length}
                    aria-valuenow={outcomes.length}
                >
                    <div
                        className="h-1 rounded-full bg-accent transition-[width]"
                        style={{ width: `${(outcomes.length / questions.length) * 100}%` }}
                    />
                </div>
            </div>

            <section className="flex flex-col gap-5">
                <Markdown size="base" className="text-ink">
                    {question.body}
                </Markdown>

                {question.format === 'multiple' && (
                    <p className="text-sm font-medium text-accent">当てはまるものをすべて選んでください。</p>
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
                                    className={`flex w-full items-start gap-3 rounded-md border px-4 py-3 text-left transition-colors ${choiceStyle(checked, verdict)}`}
                                >
                                    <kbd
                                        className={`mt-0.5 min-w-6 rounded-sm border px-1.5 text-center text-xs font-medium ${
                                            checked && !verdict
                                                ? 'border-accent bg-accent text-white'
                                                : 'border-rule-strong bg-surface text-ink-muted'
                                        }`}
                                    >
                                        {i + 1}
                                    </kbd>
                                    <div className="flex grow flex-col gap-1">
                                        <Markdown className={verdict?.correct ? '[&_p]:inline [&_p]:marker' : ''}>
                                            {choice.body}
                                        </Markdown>
                                        {verdict?.explanation && (
                                            <Markdown className="text-ink-muted">{verdict.explanation}</Markdown>
                                        )}
                                    </div>
                                    {verdict && <Verdict correct={verdict.correct} chosen={checked} />}
                                </button>
                            </li>
                        );
                    })}
                </ul>
            </section>

            {failed && (
                <p role="alert" className="text-sm text-wrong">
                    解答を送れませんでした。もう一度「回答する」を押してください。
                </p>
            )}

            {result ? (
                <section className="flex flex-col gap-4" aria-live="polite">
                    <p className={`text-xl font-bold ${result.correct ? 'text-correct' : 'text-wrong'}`}>
                        {result.correct ? '✓ 正解' : '✗ 不正解'}
                    </p>
                    {result.explanation && (
                        <div className="rounded-md border-l-4 border-accent bg-surface px-5 py-4">
                            <p className="mb-1 text-sm font-bold text-accent">解説</p>
                            <Markdown>{result.explanation}</Markdown>
                        </div>
                    )}
                    <div className="flex flex-wrap items-center justify-end gap-3">
                        {/* 解いている途中の状態を失わないよう、別のタブで開く */}
                        <a
                            href={`/questions/${question.id}`}
                            target="_blank"
                            rel="noreferrer"
                            className="mr-auto text-sm text-ink-muted hover:text-accent hover:underline"
                        >
                            この問題の詳細と解答履歴 ↗
                        </a>
                        <span className="text-xs text-ink-faint">Enter キーでも進めます</span>
                        <Button onClick={next}>{isLast ? '結果を見る' : '次の問題へ'}</Button>
                    </div>
                </section>
            ) : (
                <div className="flex items-center justify-end gap-3">
                    <span className="text-xs text-ink-faint">
                        1〜{question.choices.length} キーで選び、Enter キーで回答（B キーで見直す印）
                    </span>
                    <Button onClick={() => void answer()} disabled={selected.length === 0 || http.processing}>
                        回答する
                    </Button>
                </div>
            )}
        </AppLayout>
    );
}

function choiceStyle(checked: boolean, verdict: ChoiceReview | undefined) {
    if (verdict?.correct) return 'border-correct bg-correct-soft';
    if (verdict && checked) return 'border-wrong bg-wrong-soft';
    if (verdict) return 'border-rule bg-surface opacity-70';
    if (checked) return 'border-accent bg-accent-soft';

    return 'border-rule bg-surface hover:border-rule-strong';
}

const modeLabels = { review: '復習', weak: '苦手優先', bookmarked: '見直す印', retry: '解き直し' };

// 正誤を色だけでなく記号と言葉でも示す
function Verdict({ correct, chosen }: { correct: boolean; chosen: boolean }) {
    if (correct) {
        return <span className="shrink-0 text-sm font-bold text-correct">✓ 正解{chosen && '（あなたの回答）'}</span>;
    }
    if (chosen) {
        return <span className="shrink-0 text-sm font-bold text-wrong">✗ あなたの回答</span>;
    }

    return null;
}

function Summary({ exam, outcomes }: { exam: string; outcomes: Outcome[] }) {
    const correct = outcomes.filter((o) => o.correct).length;
    const rate = Math.round((correct / outcomes.length) * 100);
    const categories = [...new Set(outcomes.map((o) => o.category))].map((name) => {
        const inCategory = outcomes.filter((o) => o.category === name);

        return { name, total: inCategory.length, correct: inCategory.filter((o) => o.correct).length };
    });

    const wrong = outcomes.filter((o) => !o.correct);

    return (
        <AppLayout width="narrow">
            <Head title="結果" />

            <section className="flex flex-col gap-2">
                <p className="text-sm text-ink-muted">{exam}</p>
                <h1 className="text-2xl font-bold">
                    <span className="marker tabular-nums">
                        {outcomes.length} 問中 {correct} 問正解
                    </span>
                </h1>
                <p className="text-lg text-ink-muted tabular-nums">正答率 {rate}%</p>
            </section>

            <Card padded={false} className="overflow-hidden">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-rule text-ink-muted">
                        <tr>
                            <th className="px-5 py-3 font-medium">分野</th>
                            <th className="px-5 py-3 text-right font-medium">正解 / 出題</th>
                            <th className="px-5 py-3 text-right font-medium">正答率</th>
                        </tr>
                    </thead>
                    <tbody>
                        {categories.map((c) => (
                            <tr key={c.name} className="border-b border-rule last:border-0">
                                <td className="px-5 py-3">{c.name}</td>
                                <td className="px-5 py-3 text-right tabular-nums">
                                    {c.correct} / {c.total}
                                </td>
                                <td className="px-5 py-3 text-right tabular-nums">
                                    {Math.round((c.correct / c.total) * 100)}%
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </Card>

            {wrong.length > 0 && (
                <Card padded={false} className="overflow-hidden">
                    <h2 className="px-5 pt-4 pb-2 text-sm font-bold">間違えた問題（{wrong.length} 問）</h2>
                    <ul>
                        {wrong.map((o) => (
                            <li key={o.id} className="border-t border-rule">
                                <a
                                    href={`/questions/${o.id}`}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="flex items-start justify-between gap-4 px-5 py-3 text-sm hover:bg-accent-soft"
                                >
                                    <span className="flex flex-col gap-0.5">
                                        <span className="line-clamp-2">{plain(o.body)}</span>
                                        <span className="text-xs text-ink-faint">{o.category}</span>
                                    </span>
                                    <span className="shrink-0 text-ink-muted">詳細 ↗</span>
                                </a>
                            </li>
                        ))}
                    </ul>
                </Card>
            )}

            <div className="flex flex-wrap gap-3">
                {wrong.length > 0 && (
                    <ButtonLink href="/practice/retries" method="post" as="button">
                        間違えた問題を解き直す（{wrong.length} 問）
                    </ButtonLink>
                )}
                <ButtonLink href="/practice/create" variant={wrong.length > 0 ? 'secondary' : 'primary'}>
                    もう一度解く
                </ButtonLink>
                <ButtonLink href="/" variant="secondary">
                    ホームに戻る
                </ButtonLink>
            </div>
        </AppLayout>
    );
}

// 一覧では Markdown の太字とコードの記号を外し、改行をまとめた 1 つの文として出す
function plain(body: string) {
    return body
        .replace(/\*\*|`/g, '')
        .replace(/\s+/g, ' ')
        .trim();
}
