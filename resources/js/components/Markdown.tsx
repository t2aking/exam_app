import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

interface Props {
    children: string;
    size?: 'sm' | 'base';
    className?: string;
}

// 問題文などの Markdown を表示する。react-markdown は HTML を文字列として表示するので、埋め込まれた HTML は実行されない。
export default function Markdown({ children, size = 'sm', className = '' }: Props) {
    return (
        <div
            className={`prose max-w-none ${size === 'base' ? 'prose-base' : 'prose-sm'} text-inherit prose-headings:text-ink prose-strong:text-inherit prose-code:rounded-sm prose-code:bg-paper prose-code:px-1 prose-code:font-medium prose-code:text-ink prose-code:before:content-none prose-code:after:content-none prose-pre:bg-ink prose-pre:text-white prose-table:my-2 prose-th:text-ink ${className}`}
        >
            <ReactMarkdown remarkPlugins={[remarkGfm]}>{children}</ReactMarkdown>
        </div>
    );
}
