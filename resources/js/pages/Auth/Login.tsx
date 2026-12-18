import { Form, Head } from '@inertiajs/react';

export default function Login() {
    return (
        <>
            <Head title="ログイン" />

            <main className="flex min-h-screen items-center justify-center bg-gray-50 px-6 text-gray-900">
                <div className="w-full max-w-sm rounded-lg border border-gray-200 bg-white p-8 shadow-sm">
                    <h1 className="mb-6 text-xl font-semibold">ログイン</h1>

                    <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-4">
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="email" className="text-sm font-medium">
                                        メールアドレス
                                    </label>
                                    <input
                                        id="email"
                                        type="email"
                                        name="email"
                                        autoComplete="username"
                                        autoFocus
                                        required
                                        aria-invalid={errors.email ? true : undefined}
                                        aria-describedby={errors.email ? 'email-error' : undefined}
                                        className="rounded-md border border-gray-300 px-3 py-2 text-sm"
                                    />
                                    {errors.email && (
                                        <p id="email-error" className="text-sm text-red-700">
                                            {errors.email}
                                        </p>
                                    )}
                                </div>

                                <div className="flex flex-col gap-1">
                                    <label htmlFor="password" className="text-sm font-medium">
                                        パスワード
                                    </label>
                                    <input
                                        id="password"
                                        type="password"
                                        name="password"
                                        autoComplete="current-password"
                                        required
                                        aria-invalid={errors.password ? true : undefined}
                                        aria-describedby={errors.password ? 'password-error' : undefined}
                                        className="rounded-md border border-gray-300 px-3 py-2 text-sm"
                                    />
                                    {errors.password && (
                                        <p id="password-error" className="text-sm text-red-700">
                                            {errors.password}
                                        </p>
                                    )}
                                </div>

                                <label className="flex items-center gap-2 text-sm">
                                    <input type="checkbox" name="remember" value="1" />
                                    ログインしたままにする
                                </label>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md bg-gray-900 px-4 py-2 text-sm text-white hover:bg-gray-700 disabled:opacity-50"
                                >
                                    {processing ? 'ログイン中…' : 'ログイン'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </main>
        </>
    );
}
