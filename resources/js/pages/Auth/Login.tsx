import { Form, Head } from '@inertiajs/react';

import { Button } from '../../components/Button';

export default function Login() {
    return (
        <>
            <Head title="ログイン" />

            <main className="flex min-h-screen items-center justify-center px-6">
                <div className="flex w-full max-w-sm flex-col gap-6">
                    <div className="flex flex-col gap-1">
                        <p className="text-xl font-bold tracking-tight">想定問題集</p>
                        <h1 className="text-sm text-ink-muted">ログインして続きから勉強する</h1>
                    </div>

                    <Form
                        action="/login"
                        method="post"
                        resetOnError={['password']}
                        className="flex flex-col gap-4 rounded-md border border-rule bg-surface p-6"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field label="メールアドレス" name="email" error={errors.email}>
                                    <input
                                        id="email"
                                        type="email"
                                        name="email"
                                        autoComplete="username"
                                        autoFocus
                                        required
                                        aria-invalid={errors.email ? true : undefined}
                                        aria-describedby={errors.email ? 'email-error' : undefined}
                                        className={inputClass}
                                    />
                                </Field>

                                <Field label="パスワード" name="password" error={errors.password}>
                                    <input
                                        id="password"
                                        type="password"
                                        name="password"
                                        autoComplete="current-password"
                                        required
                                        aria-invalid={errors.password ? true : undefined}
                                        aria-describedby={errors.password ? 'password-error' : undefined}
                                        className={inputClass}
                                    />
                                </Field>

                                <label className="flex items-center gap-2 text-sm text-ink-muted">
                                    <input type="checkbox" name="remember" value="1" className="accent-accent" />
                                    ログインしたままにする
                                </label>

                                <Button type="submit" disabled={processing} className="w-full">
                                    {processing ? 'ログインしています…' : 'ログイン'}
                                </Button>
                            </>
                        )}
                    </Form>
                </div>
            </main>
        </>
    );
}

const inputClass =
    'rounded-md border border-rule-strong bg-surface px-3 py-2 text-sm aria-invalid:border-wrong focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent/20';

function Field({
    label,
    name,
    error,
    children,
}: {
    label: string;
    name: string;
    error?: string;
    children: React.ReactNode;
}) {
    return (
        <div className="flex flex-col gap-1">
            <label htmlFor={name} className="text-sm font-medium">
                {label}
            </label>
            {children}
            {error && (
                <p id={`${name}-error`} className="text-sm text-wrong">
                    {error}
                </p>
            )}
        </div>
    );
}
