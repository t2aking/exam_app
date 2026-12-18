import { Form, Head, usePage } from '@inertiajs/react';

import { Button } from '../../components/Button';
import Card from '../../components/Card';
import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';

interface Exam {
    id: number;
    code: string;
    name: string;
    questions_count: number;
}

interface ImportSummary {
    exam: string;
    created: number;
    updated: number;
    retired: number;
}

interface Problem {
    question_id: string;
    location: string;
    message: string;
}

export default function Create({ exams }: { exams: Exam[] }) {
    const { importSummary, importProblems } = usePage().flash as {
        importSummary?: ImportSummary;
        importProblems?: Problem[];
    };

    return (
        <AppLayout>
            <Head title="問題の取り込み" />

            <PageHeader
                title="問題の取り込み"
                description="問題集ファイル（JSON）を取り込みます。同じ「試験コード + 問題 ID」の問題は上書きされ、解答履歴は残ります。ファイルにない問題は削除されません。"
            />

            {importSummary && (
                <div role="status" className="rounded-md border border-correct/30 bg-correct-soft px-5 py-4">
                    <p className="font-medium text-correct">✓ 「{importSummary.exam}」を取り込みました</p>
                    <p className="mt-1 text-sm tabular-nums">
                        新規 {importSummary.created} 件、更新 {importSummary.updated} 件、廃止 {importSummary.retired}{' '}
                        件
                    </p>
                </div>
            )}

            {importProblems && importProblems.length > 0 && (
                <div role="alert" className="rounded-md border border-wrong/30 bg-wrong-soft px-5 py-4">
                    <p className="font-medium text-wrong">
                        ✗ {importProblems.length}{' '}
                        件の誤りがあるため、取り込みませんでした。ファイルを直してもう一度取り込んでください。
                    </p>
                    <table className="mt-3 w-full text-left text-sm">
                        <thead className="text-ink-muted">
                            <tr>
                                <th className="py-1 pr-4 font-medium">問題 ID</th>
                                <th className="py-1 pr-4 font-medium">場所</th>
                                <th className="py-1 font-medium">内容</th>
                            </tr>
                        </thead>
                        <tbody>
                            {importProblems.map((problem, i) => (
                                <tr key={i} className="border-t border-wrong/20 align-top">
                                    <td className="py-1.5 pr-4 font-medium">{problem.question_id || 'ファイル全体'}</td>
                                    <td className="py-1.5 pr-4 text-ink-muted">{problem.location || '—'}</td>
                                    <td className="py-1.5">{problem.message}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}

            <Card>
                <Form action="/question-imports" method="post" resetOnSuccess className="flex flex-col gap-3">
                    {({ errors, processing }) => (
                        <>
                            <label htmlFor="file" className="text-sm font-medium">
                                問題集ファイル
                            </label>
                            <div className="flex flex-wrap items-center gap-3">
                                <input
                                    id="file"
                                    type="file"
                                    name="file"
                                    accept=".json,application/json"
                                    aria-invalid={errors.file ? true : undefined}
                                    aria-describedby={errors.file ? 'file-error' : undefined}
                                    className="block text-sm text-ink-muted file:mr-3 file:rounded-md file:border file:border-rule-strong file:bg-surface file:px-3 file:py-1.5 file:text-sm file:text-ink hover:file:border-accent hover:file:text-accent"
                                />
                                <Button type="submit" disabled={processing}>
                                    {processing ? '取り込んでいます…' : '取り込む'}
                                </Button>
                            </div>
                            {errors.file && (
                                <p id="file-error" className="text-sm text-wrong">
                                    {errors.file}
                                </p>
                            )}
                        </>
                    )}
                </Form>
            </Card>

            <section className="flex flex-col gap-3">
                <h2 className="text-lg font-bold">登録済みの試験</h2>
                {exams.length === 0 ? (
                    <p className="text-sm text-ink-muted">まだ試験がありません。</p>
                ) : (
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-rule text-ink-muted">
                            <tr>
                                <th className="py-2 pr-4 font-medium">試験</th>
                                <th className="py-2 pr-4 font-medium">コード</th>
                                <th className="py-2 text-right font-medium">問題数</th>
                            </tr>
                        </thead>
                        <tbody>
                            {exams.map((exam) => (
                                <tr key={exam.id} className="border-b border-rule">
                                    <td className="py-2.5 pr-4">{exam.name}</td>
                                    <td className="py-2.5 pr-4 text-ink-muted">{exam.code}</td>
                                    <td className="py-2.5 text-right tabular-nums">{exam.questions_count}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </section>
        </AppLayout>
    );
}
