import { Form, Head } from '@inertiajs/react';
import { useState, type ComponentProps, type ReactNode } from 'react';

import { Button, ButtonLink } from '../../components/Button';
import Card from '../../components/Card';
import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';

interface Category {
    id: number;
    name: string;
    questions_count: number;
    review_count: number;
    bookmark_count: number;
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
    const [mode, setMode] = useState<Mode>(
        modes.includes(selected.mode as Mode) ? (selected.mode as Mode) : 'category',
    );
    const reviews = exam ? reviewTotal(exam) : 0;
    const bookmarks = exam ? exam.categories.reduce((sum, c) => sum + c.bookmark_count, 0) : 0;

    return (
        <AppLayout>
            <Head title="問題を解く" />

            <PageHeader title="問題を解く" description="試験と出題のしかたを選んで始めます。" />

            {exams.length === 0 ? (
                <Card className="flex flex-col items-start gap-3">
                    <p>まだ問題がありません。問題集ファイルを取り込むと始められます。</p>
                    <ButtonLink href="/question-imports/create">問題を取り込む</ButtonLink>
                </Card>
            ) : (
                <Form action="/practice" method="post" className="flex flex-col gap-8">
                    {({ errors, processing }) => (
                        <>
                            <Section title="試験" error={errors.exam_id}>
                                <div className="grid gap-2 sm:grid-cols-2">
                                    {exams.map((e) => (
                                        <Option
                                            key={e.id}
                                            type="radio"
                                            name="exam_id"
                                            value={e.id}
                                            checked={e.id === examId}
                                            onChange={() => {
                                                setExamId(e.id);
                                                setMode('category');
                                            }}
                                            label={e.name}
                                            note={`${total(e)} 問`}
                                        />
                                    ))}
                                </div>
                            </Section>

                            <Section title="出題のしかた" error={errors.mode}>
                                <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-4">
                                    <Option
                                        type="radio"
                                        name="mode"
                                        value="category"
                                        checked={mode === 'category'}
                                        onChange={() => setMode('category')}
                                        label="選んだ分野から"
                                        note="分野の中からランダムに出題"
                                    />
                                    <Option
                                        type="radio"
                                        name="mode"
                                        value="review"
                                        checked={mode === 'review'}
                                        onChange={() => setMode('review')}
                                        disabled={reviews === 0}
                                        label="復習"
                                        note={`間違えた問題 ${reviews} 問`}
                                    />
                                    <Option
                                        type="radio"
                                        name="mode"
                                        value="weak"
                                        checked={mode === 'weak'}
                                        onChange={() => setMode('weak')}
                                        label="苦手を優先"
                                        note="苦手なものほど出やすい"
                                    />
                                    <Option
                                        type="radio"
                                        name="mode"
                                        value="bookmarked"
                                        checked={mode === 'bookmarked'}
                                        onChange={() => setMode('bookmarked')}
                                        disabled={bookmarks === 0}
                                        label="見直す印の問題"
                                        note={`印を付けた問題 ${bookmarks} 問`}
                                    />
                                </div>
                                <p className="text-sm text-ink-muted">
                                    {
                                        {
                                            weak: '正答率の低い分野の問題、最後に間違えた問題、まだ解いていない問題ほど出やすくなります。',
                                            bookmarked:
                                                '「あとで見直す」印は、解答画面・問題の詳細・問題の一覧で付け外しできます。',
                                            category:
                                                '間違えた問題は、そのあと 2 回続けて正解するまで復習の対象に残ります。',
                                            review: '間違えた問題は、そのあと 2 回続けて正解するまで復習の対象に残ります。',
                                        }[mode]
                                    }
                                </p>
                            </Section>

                            {exam && (
                                <Section key={exam.id} title="分野" error={errors.category_ids}>
                                    <div className="grid gap-2 sm:grid-cols-2">
                                        {exam.categories.map((c) => (
                                            <Option
                                                key={c.id}
                                                type="checkbox"
                                                name="category_ids[]"
                                                value={c.id}
                                                defaultChecked={c.questions_count > 0}
                                                disabled={c.questions_count === 0}
                                                label={c.name}
                                                note={categoryNote(c)}
                                            />
                                        ))}
                                    </div>
                                </Section>
                            )}

                            <Section title="出題数" error={errors.count}>
                                <div className="flex flex-wrap gap-2">
                                    {counts.map((c) => (
                                        <Option
                                            key={c.value}
                                            type="radio"
                                            name="count"
                                            value={c.value}
                                            defaultChecked={c.value === 10}
                                            label={c.label}
                                        />
                                    ))}
                                </div>
                            </Section>

                            <div>
                                <Button type="submit" disabled={processing}>
                                    始める
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            )}
        </AppLayout>
    );
}

function Section({ title, error, children }: { title: string; error?: string; children: ReactNode }) {
    return (
        <fieldset className="flex flex-col gap-3">
            <legend className="mb-3 text-base font-bold">{title}</legend>
            {children}
            {error && <p className="text-sm text-wrong">{error}</p>}
        </fieldset>
    );
}

type OptionProps = ComponentProps<'input'> & { label: string; note?: string };

// 選べる項目を、押しやすい大きさの枠で表示する
function Option({ label, note, className = '', ...input }: OptionProps) {
    return (
        <label
            className={`flex cursor-pointer items-start gap-3 rounded-md border border-rule bg-surface px-4 py-3 hover:border-rule-strong has-checked:border-accent has-checked:bg-accent-soft has-disabled:cursor-not-allowed has-disabled:opacity-50 has-focus-visible:outline-2 has-focus-visible:outline-accent ${className}`}
        >
            <input className="mt-1.5 accent-accent" {...input} />
            <span className="flex flex-col">
                <span className="font-medium">{label}</span>
                {note && <span className="text-sm text-ink-muted tabular-nums">{note}</span>}
            </span>
        </label>
    );
}

const modes = ['category', 'review', 'weak', 'bookmarked'] as const;
type Mode = (typeof modes)[number];

function categoryNote(c: Category) {
    return [
        `${c.questions_count} 問`,
        c.review_count > 0 && `復習 ${c.review_count} 問`,
        c.bookmark_count > 0 && `見直す印 ${c.bookmark_count} 問`,
    ]
        .filter(Boolean)
        .join('、');
}

function total(exam: Exam) {
    return exam.categories.reduce((sum, c) => sum + c.questions_count, 0);
}

function reviewTotal(exam: Exam) {
    return exam.categories.reduce((sum, c) => sum + c.review_count, 0);
}
