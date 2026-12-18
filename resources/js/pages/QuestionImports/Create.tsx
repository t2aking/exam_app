import { Form, Head, usePage } from '@inertiajs/react';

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

interface Props {
    exams: Exam[];
}

export default function Create({ exams }: Props) {
    const { importSummary, importProblems } = usePage().flash as {
        importSummary?: ImportSummary;
        importProblems?: Problem[];
    };

    return (
        <AppLayout>
            <Head title="問題の取り込み" />

            <main className="mx-auto flex max-w-4xl flex-col gap-8 px-6 py-10 text-gray-900">
                <header className="flex flex-col gap-2">
                    <h1 className="text-2xl font-semibold">問題の取り込み</h1>
                    <p className="text-sm text-gray-600">
                        問題集ファイル（JSON）を選んで取り込みます。同じ「試験コード +
                        問題ID」の問題は上書きされ、解答履歴は残ります。ファイルにない問題は削除されません。
                    </p>
                </header>

                {importSummary && (
                    <div role="status" className="rounded-md border border-green-300 bg-green-50 px-4 py-3 text-sm">
                        <p className="font-medium text-green-900">「{importSummary.exam}」を取り込みました。</p>
                        <p className="mt-1 text-green-800">
                            新規 {importSummary.created} 件 / 更新 {importSummary.updated} 件 / 廃止{' '}
                            {importSummary.retired} 件
                        </p>
                    </div>
                )}

                {importProblems && importProblems.length > 0 && (
                    <div role="alert" className="rounded-md border border-red-300 bg-red-50 px-4 py-3 text-sm">
                        <p className="font-medium text-red-900">
                            {importProblems.length} 件の問題があるため、取り込みませんでした（何も変更していません）。
                        </p>
                        <table className="mt-3 w-full text-left">
                            <thead className="text-red-900">
                                <tr>
                                    <th className="py-1 pr-4 font-medium">問題ID</th>
                                    <th className="py-1 pr-4 font-medium">場所</th>
                                    <th className="py-1 font-medium">内容</th>
                                </tr>
                            </thead>
                            <tbody className="text-red-800">
                                {importProblems.map((problem, i) => (
                                    <tr key={i} className="border-t border-red-200 align-top">
                                        <td className="py-1 pr-4 font-mono">
                                            {problem.question_id || '（ファイル全体）'}
                                        </td>
                                        <td className="py-1 pr-4 font-mono">{problem.location || '—'}</td>
                                        <td className="py-1">{problem.message}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}

                <Form action="/question-imports" method="post" resetOnSuccess className="flex flex-col gap-3">
                    {({ errors, processing }) => (
                        <>
                            <label htmlFor="file" className="text-sm font-medium">
                                問題集ファイル
                            </label>
                            <div className="flex items-center gap-3">
                                <input
                                    id="file"
                                    type="file"
                                    name="file"
                                    accept=".json,application/json"
                                    aria-invalid={errors.file ? true : undefined}
                                    aria-describedby={errors.file ? 'file-error' : undefined}
                                    className="block text-sm file:mr-3 file:rounded-md file:border file:border-gray-300 file:bg-white file:px-3 file:py-1.5 file:text-sm hover:file:bg-gray-50"
                                />
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md bg-gray-900 px-4 py-1.5 text-sm text-white hover:bg-gray-700 disabled:opacity-50"
                                >
                                    {processing ? '取り込み中…' : '取り込む'}
                                </button>
                            </div>
                            {errors.file && (
                                <p id="file-error" className="text-sm text-red-700">
                                    {errors.file}
                                </p>
                            )}
                        </>
                    )}
                </Form>

                <section className="flex flex-col gap-3">
                    <h2 className="text-lg font-semibold">登録済みの試験</h2>
                    {exams.length === 0 ? (
                        <p className="text-sm text-gray-600">まだ試験がありません。</p>
                    ) : (
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-gray-200 text-gray-600">
                                <tr>
                                    <th className="py-2 pr-4 font-medium">試験</th>
                                    <th className="py-2 pr-4 font-medium">コード</th>
                                    <th className="py-2 text-right font-medium">問題数</th>
                                </tr>
                            </thead>
                            <tbody>
                                {exams.map((exam) => (
                                    <tr key={exam.id} className="border-b border-gray-100">
                                        <td className="py-2 pr-4">{exam.name}</td>
                                        <td className="py-2 pr-4 font-mono text-gray-600">{exam.code}</td>
                                        <td className="py-2 text-right tabular-nums">{exam.questions_count}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )}
                </section>
            </main>
        </AppLayout>
    );
}
