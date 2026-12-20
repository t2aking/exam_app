import { Head, Link, router } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

import Badge from '../../components/Badge';
import BookmarkButton, { toggleBookmark } from '../../components/BookmarkButton';
import { Button, ButtonLink } from '../../components/Button';
import Card from '../../components/Card';
import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';

type Status = 'unanswered' | 'review' | 'mastered';

interface QuestionRow {
    id: number;
    external_id: string;
    category: string;
    excerpt: string;
    status: Status;
    answered: number;
    correct: number;
    accuracy: number | null;
    last_answered_on: string | null;
    retired: boolean;
    bookmarked: boolean;
}

interface PageLink {
    url: string | null;
    label: string;
    page?: number;
    active: boolean;
}

interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
    from: number | null;
    to: number | null;
    prev_page_url: string | null;
    next_page_url: string | null;
    links: PageLink[];
}

interface Filters {
    category: number;
    status: Status | '';
    retired: boolean;
    bookmarked: boolean;
    q: string;
}

interface Props {
    exam: { id: number; name: string };
    categories: { id: number; name: string }[];
    filters: Filters;
    questions: Paginator<QuestionRow>;
}

const statuses: { value: Status; label: string; tone: 'neutral' | 'caution' | 'correct' }[] = [
    { value: 'unanswered', label: '未解答', tone: 'neutral' },
    { value: 'review', label: '復習待ち', tone: 'caution' },
    { value: 'mastered', label: '正解済み', tone: 'correct' },
];

const fieldClass =
    'rounded-sm border border-rule-strong bg-surface px-3 py-2 text-sm focus:border-accent focus:outline-2 focus:outline-accent/30';

export default function Questions({ exam, categories, filters, questions }: Props) {
    const [form, setForm] = useState(filters);
    const filtered =
        filters.category !== 0 || filters.status !== '' || filters.retired || filters.bookmarked || filters.q !== '';

    function search(e: FormEvent) {
        e.preventDefault();
        router.get(`/exams/${exam.id}/questions`, query(form), { preserveState: true, preserveScroll: true });
    }

    return (
        <AppLayout>
            <Head title={`問題の一覧 - ${exam.name}`} />

            <PageHeader
                title="問題の一覧"
                description={exam.name}
                actions={
                    <>
                        <ButtonLink href={`/exams/${exam.id}/stats`} variant="secondary">
                            学習の記録
                        </ButtonLink>
                        <ButtonLink href="/" variant="secondary">
                            ホームに戻る
                        </ButtonLink>
                    </>
                }
            />

            <Card>
                <form onSubmit={search} className="flex flex-wrap items-end gap-4" role="search">
                    <label className="flex min-w-60 flex-1 flex-col gap-1.5 text-sm">
                        <span className="font-medium">キーワード</span>
                        <input
                            type="search"
                            className={fieldClass}
                            value={form.q}
                            onChange={(e) => setForm({ ...form, q: e.target.value })}
                            placeholder="問題文・選択肢・解説・問題 ID"
                        />
                    </label>
                    <label className="flex flex-col gap-1.5 text-sm">
                        <span className="font-medium">分野</span>
                        <select
                            className={fieldClass}
                            value={form.category}
                            onChange={(e) => setForm({ ...form, category: Number(e.target.value) })}
                        >
                            <option value={0}>すべて</option>
                            {categories.map((c) => (
                                <option key={c.id} value={c.id}>
                                    {c.name}
                                </option>
                            ))}
                        </select>
                    </label>
                    <label className="flex flex-col gap-1.5 text-sm">
                        <span className="font-medium">状態</span>
                        <select
                            className={fieldClass}
                            value={form.status}
                            onChange={(e) => setForm({ ...form, status: e.target.value as Filters['status'] })}
                        >
                            <option value="">すべて</option>
                            {statuses.map((s) => (
                                <option key={s.value} value={s.value}>
                                    {s.label}
                                </option>
                            ))}
                        </select>
                    </label>
                    <label className="flex items-center gap-2 py-2 text-sm">
                        <input
                            type="checkbox"
                            className="accent-accent"
                            checked={form.retired}
                            onChange={(e) => setForm({ ...form, retired: e.target.checked })}
                        />
                        廃止した問題も含める
                    </label>
                    <label className="flex items-center gap-2 py-2 text-sm">
                        <input
                            type="checkbox"
                            className="accent-accent"
                            checked={form.bookmarked}
                            onChange={(e) => setForm({ ...form, bookmarked: e.target.checked })}
                        />
                        見直す印ありだけ
                    </label>
                    <div className="flex gap-3">
                        <Button type="submit">絞り込む</Button>
                        {filtered && (
                            <ButtonLink href={`/exams/${exam.id}/questions`} variant="ghost">
                                条件をクリア
                            </ButtonLink>
                        )}
                    </div>
                </form>
            </Card>

            <Card padded={false} className="overflow-x-auto">
                <div className="flex items-baseline justify-between gap-4 px-6 pt-5 pb-3">
                    <p className="text-sm text-ink-muted">
                        <span className="font-bold text-ink tabular-nums">{questions.total}</span> 問
                        {questions.from !== null && (
                            <span className="tabular-nums">
                                （{questions.from}〜{questions.to} 問目）
                            </span>
                        )}
                    </p>
                </div>
                {questions.data.length === 0 ? (
                    <p className="mx-6 mb-6 flex h-32 items-center justify-center rounded-sm border border-dashed border-rule text-sm text-ink-faint">
                        条件に合う問題がありません
                    </p>
                ) : (
                    <table className="w-full min-w-[44rem] text-left text-sm">
                        <thead className="border-y border-rule bg-paper whitespace-nowrap text-ink-muted">
                            <tr>
                                <th className="py-2 pr-2 pl-6 font-medium">
                                    <span className="sr-only">見直す印</span>
                                </th>
                                <th className="py-2 pr-4 font-medium">問題 ID</th>
                                <th className="py-2 pr-4 font-medium">問題文 / 分野</th>
                                <th className="py-2 pr-4 font-medium">状態</th>
                                <th className="py-2 pr-4 text-right font-medium">解答数</th>
                                <th className="py-2 pr-4 text-right font-medium">正答率</th>
                                <th className="py-2 pr-6 text-right font-medium">最後に解いた日</th>
                            </tr>
                        </thead>
                        <tbody>
                            {questions.data.map((q) => (
                                <tr key={q.id} className="border-b border-rule align-top last:border-0">
                                    <td className="py-2.5 pr-2 pl-6">
                                        <BookmarkButton
                                            compact
                                            marked={q.bookmarked}
                                            onClick={() => toggleBookmark(q.id, q.bookmarked)}
                                        />
                                    </td>
                                    <td className="py-3 pr-4 font-mono text-xs whitespace-nowrap">
                                        <Link href={`/questions/${q.id}`} className="text-accent hover:underline">
                                            {q.external_id}
                                        </Link>
                                    </td>
                                    <td className="py-3 pr-4">
                                        <Link href={`/questions/${q.id}`} className="line-clamp-2 hover:text-accent">
                                            {q.excerpt}
                                        </Link>
                                        <p className="mt-1 text-xs text-ink-faint">{q.category}</p>
                                    </td>
                                    <td className="py-3 pr-4 whitespace-nowrap">
                                        <span className="flex gap-1.5">
                                            <StatusBadge status={q.status} />
                                            {q.retired && <Badge>廃止</Badge>}
                                        </span>
                                    </td>
                                    <td className="py-3 pr-4 text-right tabular-nums">{q.answered}</td>
                                    <td className="py-3 pr-4 text-right whitespace-nowrap tabular-nums">
                                        {q.accuracy === null ? (
                                            <span className="text-ink-faint">-</span>
                                        ) : (
                                            percent(q.accuracy)
                                        )}
                                    </td>
                                    <td className="py-3 pr-6 text-right whitespace-nowrap tabular-nums">
                                        {q.last_answered_on ?? <span className="text-ink-faint">-</span>}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </Card>

            {questions.last_page > 1 && <Pagination questions={questions} />}
        </AppLayout>
    );
}

function StatusBadge({ status }: { status: Status }) {
    const s = statuses.find((s) => s.value === status)!;

    return <Badge tone={s.tone}>{s.label}</Badge>;
}

function Pagination({ questions }: { questions: Paginator<QuestionRow> }) {
    const pages = questions.links.slice(1, -1);
    const edge = 'rounded-sm px-3 py-1.5 text-sm';

    return (
        <nav aria-label="ページ" className="flex flex-wrap items-center justify-center gap-1">
            <PageLink href={questions.prev_page_url} className={edge}>
                前へ
            </PageLink>
            {pages.map((link, i) =>
                link.url === null ? (
                    <span key={`gap-${i}`} className="px-2 text-ink-faint">
                        …
                    </span>
                ) : (
                    <PageLink
                        key={link.label}
                        href={link.url}
                        active={link.active}
                        className="min-w-9 rounded-sm px-2 py-1.5 text-center text-sm tabular-nums"
                    >
                        {link.label}
                    </PageLink>
                ),
            )}
            <PageLink href={questions.next_page_url} className={edge}>
                次へ
            </PageLink>
        </nav>
    );
}

function PageLink({
    href,
    active = false,
    className,
    children,
}: {
    href: string | null;
    active?: boolean;
    className: string;
    children: string;
}) {
    if (href === null) {
        return <span className={`${className} text-ink-faint`}>{children}</span>;
    }
    if (active) {
        return (
            <span aria-current="page" className={`${className} bg-accent font-medium text-white`}>
                {children}
            </span>
        );
    }

    return (
        <Link href={href} className={`${className} text-ink hover:bg-accent-soft hover:text-accent`}>
            {children}
        </Link>
    );
}

// 空の条件は URL に残さない
function query(form: Filters) {
    return {
        ...(form.q.trim() !== '' && { q: form.q.trim() }),
        ...(form.category !== 0 && { category: form.category }),
        ...(form.status !== '' && { status: form.status }),
        ...(form.retired && { retired: 1 }),
        ...(form.bookmarked && { bookmarked: 1 }),
    };
}

function percent(accuracy: number) {
    return `${Math.round(accuracy * 100)}%`;
}
