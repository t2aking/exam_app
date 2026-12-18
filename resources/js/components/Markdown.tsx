import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

// 問題文などの Markdown を表示する。react-markdown は HTML を文字列として表示するので、埋め込まれた HTML は実行されない。
export default function Markdown({ children, className = '' }: { children: string; className?: string }) {
    return (
        <div
            className={`prose prose-sm max-w-none prose-pre:bg-gray-900 prose-table:my-2 prose-code:before:content-none prose-code:after:content-none ${className}`}
        >
            <ReactMarkdown remarkPlugins={[remarkGfm]}>{children}</ReactMarkdown>
        </div>
    );
}
