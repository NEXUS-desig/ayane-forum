import type { ReactNode } from 'react'

export type IconName =
  | 'home'
  | 'grid'
  | 'chat'
  | 'bell'
  | 'user'
  | 'shield'
  | 'plus'
  | 'sun'
  | 'moon'
  | 'arrow-right'
  | 'arrow-left'
  | 'arrow-up-right'
  | 'chevron-right'
  | 'chevron-down'
  | 'eye'
  | 'heart'
  | 'bookmark'
  | 'message'
  | 'users'
  | 'clock'
  | 'edit'
  | 'trash'
  | 'x'
  | 'check'
  | 'send'
  | 'settings'
  | 'download'
  | 'refresh'
  | 'lock'
  | 'star'
  | 'sparkle'
  | 'logout'
  | 'reply'
  | 'alert'
  | 'file'
  | 'database'
  | 'image'
  | 'more'
  | 'link'
  | 'trophy'
  | 'calendar'
  | 'flame'
  | 'compass'

const paths: Record<IconName, ReactNode> = {
  home: (
    <>
      <path d="M3 10.8 12 3.5l9 7.3" />
      <path d="M5.5 9.4V20.5h13V9.4" />
      <path d="M9.5 20.5v-6h5v6" />
    </>
  ),
  grid: (
    <>
      <rect x="3.5" y="3.5" width="7" height="7" rx="1.5" />
      <rect x="13.5" y="3.5" width="7" height="7" rx="1.5" />
      <rect x="3.5" y="13.5" width="7" height="7" rx="1.5" />
      <rect x="13.5" y="13.5" width="7" height="7" rx="1.5" />
    </>
  ),
  chat: (
    <path d="M20.5 11.8c0 4.1-3.8 7.4-8.5 7.4-1.3 0-2.6-.25-3.7-.7L3.5 20.5l1.6-4A7 7 0 0 1 3.5 11.8c0-4.1 3.8-7.4 8.5-7.4s8.5 3.3 8.5 7.4Z" />
  ),
  bell: (
    <>
      <path d="M18 8.5a6 6 0 1 0-12 0c0 6-2.5 6.5-2.5 8h17c0-1.5-2.5-2-2.5-8Z" />
      <path d="M10 20.5a2.2 2.2 0 0 0 4 0" />
    </>
  ),
  user: (
    <>
      <circle cx="12" cy="8" r="4" />
      <path d="M4.5 20.5c.8-3.6 3.7-5.5 7.5-5.5s6.7 1.9 7.5 5.5" />
    </>
  ),
  shield: (
    <>
      <path d="M12 3 4.5 6v5.6c0 4.5 3 8 7.5 9.4 4.5-1.4 7.5-4.9 7.5-9.4V6L12 3Z" />
      <path d="m8.8 11.8 2.2 2.2 4.3-4.4" />
    </>
  ),
  plus: <path d="M12 5v14M5 12h14" />,
  sun: (
    <>
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2.5v2.2M12 19.3v2.2M2.5 12h2.2M19.3 12h2.2M5.3 5.3l1.6 1.6M17.1 17.1l1.6 1.6M18.7 5.3l-1.6 1.6M6.9 17.1l-1.6 1.6" />
    </>
  ),
  moon: <path d="M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5Z" />,
  'arrow-right': <path d="M4 12h16m-6-6 6 6-6 6" />,
  'arrow-left': <path d="M20 12H4m6-6-6 6 6 6" />,
  'arrow-up-right': <path d="M7 17 17 7M8 7h9v9" />,
  'chevron-right': <path d="m9 5 7 7-7 7" />,
  'chevron-down': <path d="m5 9 7 7 7-7" />,
  eye: (
    <>
      <path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12Z" />
      <circle cx="12" cy="12" r="3" />
    </>
  ),
  heart: <path d="M12 20.5s-8-4.7-8-10.4A4.6 4.6 0 0 1 12 7.2a4.6 4.6 0 0 1 8 2.9c0 5.7-8 10.4-8 10.4Z" />,
  bookmark: <path d="M6.5 3.5h11v17L12 16.5l-5.5 4v-17Z" />,
  message: <path d="M20.5 11.8c0 4.1-3.8 7.4-8.5 7.4-1.3 0-2.6-.25-3.7-.7L3.5 20.5l1.6-4A7 7 0 0 1 3.5 11.8c0-4.1 3.8-7.4 8.5-7.4s8.5 3.3 8.5 7.4Z" />,
  users: (
    <>
      <circle cx="9" cy="8.5" r="3.5" />
      <path d="M2.5 20c.6-3.4 3.1-5.2 6.5-5.2s5.9 1.8 6.5 5.2" />
      <path d="M16 5.2a3.5 3.5 0 0 1 0 6.6M17.6 14.9c2.1.5 3.5 2.1 3.9 4.6" />
    </>
  ),
  clock: (
    <>
      <circle cx="12" cy="12" r="8.5" />
      <path d="M12 7v5.4l3.4 2" />
    </>
  ),
  edit: (
    <>
      <path d="M4 20h4.2L19 9.2 14.8 5 4 15.8V20Z" />
      <path d="m13.2 6.6 4.2 4.2" />
    </>
  ),
  trash: (
    <>
      <path d="M4.5 7h15M9.5 7V4.5h5V7M6.5 7l.9 12.5h9.2L17.5 7" />
      <path d="M10 11v5M14 11v5" />
    </>
  ),
  x: <path d="m6 6 12 12M18 6 6 18" />,
  check: <path d="m5 12.5 4.5 4.5L19 7.5" />,
  send: <path d="M21 3.5 10.5 14M21 3.5l-6.6 17-3.9-6.5-6.5-3.9 17-6.6Z" />,
  settings: (
    <>
      <circle cx="12" cy="12" r="3" />
      <path d="M12 2.8v2.4M12 18.8v2.4M2.8 12h2.4M18.8 12h2.4M5.5 5.5l1.7 1.7M16.8 16.8l1.7 1.7M18.5 5.5l-1.7 1.7M7.2 16.8l-1.7 1.7" />
    </>
  ),
  download: <path d="M12 3.5v11m-4.5-4.5L12 14.5 16.5 10M4.5 19.5h15" />,
  refresh: (
    <>
      <path d="M20 5.5v5h-5" />
      <path d="M19.2 10.5A7.5 7.5 0 1 0 19.5 15" />
    </>
  ),
  lock: (
    <>
      <rect x="5" y="10.5" width="14" height="10" rx="2" />
      <path d="M8 10.5V7.8a4 4 0 0 1 8 0v2.7" />
    </>
  ),
  star: <path d="m12 3.5 2.6 5.4 5.9.8-4.3 4.1 1 5.9L12 16.9l-5.2 2.8 1-5.9-4.3-4.1 5.9-.8L12 3.5Z" />,
  sparkle: (
    <>
      <path d="M12 3.5 13.8 9l5.5 1.8-5.5 1.8L12 18.1l-1.8-5.5-5.5-1.8L10.2 9 12 3.5Z" />
      <path d="M18.5 16.5 19 18l1.5.5-1.5.5-.5 1.5-.5-1.5L16.5 18l1.5-.5.5-1Z" />
    </>
  ),
  logout: (
    <>
      <path d="M9.5 4.5H5v15h4.5" />
      <path d="M14.5 8 19 12l-4.5 4M19 12H9.5" />
    </>
  ),
  reply: <path d="M9.5 7 4.5 11.5l5 4.5M4.5 11.5h8.8c3.4 0 6.2 2.6 6.2 6v1" />,
  alert: (
    <>
      <path d="M12 3.8 21 19.5H3L12 3.8Z" />
      <path d="M12 9.5v4.5M12 16.8v.2" />
    </>
  ),
  file: (
    <>
      <path d="M6 3.5h8l4 4v13H6v-17Z" />
      <path d="M14 3.5v4h4M9 12h6M9 15.5h6" />
    </>
  ),
  database: (
    <>
      <ellipse cx="12" cy="5.5" rx="7.5" ry="2.8" />
      <path d="M4.5 5.5v6.5c0 1.5 3.4 2.8 7.5 2.8s7.5-1.3 7.5-2.8V5.5" />
      <path d="M4.5 12v6.5c0 1.5 3.4 2.8 7.5 2.8s7.5-1.3 7.5-2.8V12" />
    </>
  ),
  image: (
    <>
      <rect x="3.5" y="4.5" width="17" height="15" rx="2.5" />
      <circle cx="8.5" cy="9.5" r="1.5" />
      <path d="m4 17 4.5-4.5 3.5 3.5 3-3 5 5" />
    </>
  ),
  more: (
    <>
      <circle cx="5" cy="12" r="1.2" fill="currentColor" stroke="none" />
      <circle cx="12" cy="12" r="1.2" fill="currentColor" stroke="none" />
      <circle cx="19" cy="12" r="1.2" fill="currentColor" stroke="none" />
    </>
  ),
  link: (
    <>
      <path d="M10 14a4.2 4.2 0 0 0 6 0l3-3a4.2 4.2 0 0 0-6-6l-1.5 1.5" />
      <path d="M14 10a4.2 4.2 0 0 0-6 0l-3 3a4.2 4.2 0 0 0 6 6l1.5-1.5" />
    </>
  ),
  trophy: (
    <>
      <path d="M7.5 4h9v5.5a4.5 4.5 0 0 1-9 0V4Z" />
      <path d="M7.5 6H4.5v1.5a3 3 0 0 0 3 3M16.5 6h3v1.5a3 3 0 0 1-3 3" />
      <path d="M12 14v3.5M8.5 20.5h7M10 17.5h4v3h-4z" />
    </>
  ),
  calendar: (
    <>
      <rect x="3.5" y="5" width="17" height="15" rx="2.2" />
      <path d="M3.5 9.5h17M8 3v4M16 3v4" />
      <path d="m9 14.2 2 2 4-4" />
    </>
  ),
  flame: (
    <>
      <path d="M12 3.5c.8 2.6 4.8 4.4 4.8 9a4.8 4.8 0 0 1-9.6 0c0-1.6.6-2.8 1.4-3.9.4 1.2 1 1.9 1.8 2.4-.2-2.6.4-5.2 1.6-7.5Z" />
      <path d="M12 20.5a2.4 2.4 0 0 0 2.4-2.4c0-1.2-.9-2-2.4-3.3-1.5 1.3-2.4 2.1-2.4 3.3a2.4 2.4 0 0 0 2.4 2.4Z" />
    </>
  ),
  compass: (
    <>
      <circle cx="12" cy="12" r="8.5" />
      <path d="m15.5 8.5-2 5-5 2 2-5 5-2Z" />
    </>
  ),
}

export default function Icon({
  name,
  className = 'w-5 h-5',
  strokeWidth = 1.7,
}: {
  name: IconName
  className?: string
  strokeWidth?: number
}) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
    >
      {paths[name]}
    </svg>
  )
}
