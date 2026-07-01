import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter'
import { vscDarkPlus } from 'react-syntax-highlighter/dist/esm/styles/prism'

interface Props {
  content: string
  className?: string
}

export default function Markdown({ content, className }: Props) {
  return (
    <div className={`prose prose-invert max-w-none prose-headings:text-[var(--color-text-primary)] prose-a:text-[var(--color-primary-glow)] prose-code:text-[var(--color-accent)] prose-pre:bg-[var(--color-bg-base)] prose-pre:border prose-pre:border-[var(--color-border)] ${className || ''}`}>
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={{
          code({ inline, className: cls, children, ...rest }: any) {
            const match = /language-(\w+)/.exec(cls || '')
            if (!inline && match) {
              return (
                <SyntaxHighlighter
                  style={vscDarkPlus}
                  language={match[1]}
                  PreTag="div"
                >
                  {String(children).replace(/\n$/, '')}
                </SyntaxHighlighter>
              )
            }
            return (
              <code className={cls} {...rest}>
                {children}
              </code>
            )
          },
        }}
      >
        {content}
      </ReactMarkdown>
    </div>
  )
}
