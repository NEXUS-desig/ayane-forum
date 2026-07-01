import { Outlet } from 'react-router-dom'
import { useAuthStore } from '../../stores/authStore'
import Header from './Header'
import Sidebar from './Sidebar'

export default function Layout() {
  const isAuthed = useAuthStore((s) => s.isAuthed)

  return (
    <div className="min-h-screen flex flex-col">
      <Header />
      <div className="flex flex-1 max-w-[var(--max-width-content)] mx-auto w-full">
        {isAuthed && <Sidebar />}
        <main className="flex-1 min-w-0 p-4">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
