import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { PrismLight as SyntaxHighlighter } from 'react-syntax-highlighter'
import { vscDarkPlus } from 'react-syntax-highlighter/dist/esm/styles/prism'
import bash from 'react-syntax-highlighter/dist/esm/languages/prism/bash'
import c from 'react-syntax-highlighter/dist/esm/languages/prism/c'
import css from 'react-syntax-highlighter/dist/esm/languages/prism/css'
import go from 'react-syntax-highlighter/dist/esm/languages/prism/go'
import java from 'react-syntax-highlighter/dist/esm/languages/prism/java'
import javascript from 'react-syntax-highlighter/dist/esm/languages/prism/javascript'
import json from 'react-syntax-highlighter/dist/esm/languages/prism/json'
import markup from 'react-syntax-highlighter/dist/esm/languages/prism/markup'
import python from 'react-syntax-highlighter/dist/esm/languages/prism/python'
import sql from 'react-syntax-highlighter/dist/esm/languages/prism/sql'
import tsx from 'react-syntax-highlighter/dist/esm/languages/prism/tsx'
import typescript from 'react-syntax-highlighter/dist/esm/languages/prism/typescript'
import yaml from 'react-syntax-highlighter/dist/esm/languages/prism/yaml'

// 只注册论坛常见语言：避免把 Prism 的全部语法打进文章页。
const languages: Record<string, typeof javascript> = {
  bash,
  c,
  css,
  go,
  java,
  javascript,
  json,
  markup,
  python,
  sql,
  tsx,
  typescript,
  yaml,
}
Object.entries(languages).forEach(([name, lang]) => SyntaxHighlighter.registerLanguage(name, lang))

const ALIASES: Record<string, string> = {
  js: 'javascript',
  jsx: 'javascript',
  ts: 'typescript',
  sh: 'bash',
  shell: 'bash',
  zsh: 'bash',
  py: 'python',
  html: 'markup',
  xml: 'markup',
  svg: 'markup',
  yml: 'yaml',
}

interface Props {
  content: string
  className?: string
}

export default function Markdown({ content, className }: Props) {
  return (
    <div className={`md-body ${className || ''}`}>
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={{
          a({ href, children, ...rest }) {
            const external = !!href && /^https?:\/\//.test(href)
            return (
              <a
                href={href}
                {...rest}
                {...(external ? { target: '_blank', rel: 'noopener noreferrer nofollow' } : {})}
              >
                {children}
                {external && <span className="sr-only">（在新标签页打开）</span>}
              </a>
            )
          },
          img({ src, alt, ...rest }) {
            return (
              <img
                src={typeof src === 'string' ? src : undefined}
                alt={alt || ''}
                loading="lazy"
                decoding="async"
                {...rest}
              />
            )
          },
          table({ children, ...rest }) {
            return (
              <div className="md-table-wrap">
                <table {...rest}>{children}</table>
              </div>
            )
          },
          code({ className, children, ...rest }) {
            const match = /language-(\w+)/.exec(className || '')
            const raw = match?.[1]?.toLowerCase()
            const lang = raw ? ALIASES[raw] || raw : ''
            const code = String(children).replace(/\n$/, '')
            if (match && lang && languages[lang]) {
              return (
                <SyntaxHighlighter
                  style={vscDarkPlus}
                  language={lang}
                  PreTag="div"
                  customStyle={{ margin: 0, background: 'transparent', padding: 0 }}
                >
                  {code}
                </SyntaxHighlighter>
              )
            }
            return (
              <code className={className} {...rest}>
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
