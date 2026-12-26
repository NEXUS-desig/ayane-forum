import { lazy, Suspense, useEffect, useState } from 'react'
import { BrowserRouter, Routes, Route } from 'react-router-dom'
import Layout from './components/layout/Layout'
import ScrollToTop from './components/layout/ScrollToTop'
import { PageLoading } from './components/common/Loading'
import { RequireAuth, RequireAdmin, RedirectIfAuthed } from './hooks/useAuth'
import { userApi } from './api/user'
import { useAuthStore } from './stores/authStore'

const Home = lazy(() => import('./pages/Home'))
const Login = lazy(() => import('./pages/Login'))
const Register = lazy(() => import('./pages/Register'))
const Category = lazy(() => import('./pages/Category'))
const PostDetail = lazy(() => import('./pages/PostDetail'))
const PostEdit = lazy(() => import('./pages/PostEdit'))
const Profile = lazy(() => import('./pages/Profile'))
const Notifications = lazy(() => import('./pages/Notifications'))
const Chat = lazy(() => import('./pages/Chat'))
const Admin = lazy(() => import('./pages/Admin'))
const NotFound = lazy(() => import('./pages/NotFound'))
const Circles = lazy(() => import('./pages/Circles'))
const UserProfile = lazy(() => import('./pages/UserProfile'))
const Leaderboard = lazy(() => import('./pages/Leaderboard'))

export default function App() {
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const user = useAuthStore((s) => s.user)
  const setUser = useAuthStore((s) => s.setUser)
  const clear = useAuthStore((s) => s.clear)
  // 刷新后只有 token、没有用户对象时，先拉一次 profile，再渲染路由。
  // 否则 RequireAdmin 会把已登录的管理员错误地重定向到首页。
  const [hydrating, setHydrating] = useState(isAuthed && !user)

  useEffect(() => {
    if (!isAuthed || user) {
      setHydrating(false)
      return
    }
    let alive = true
    setHydrating(true)
    userApi
      .getProfile()
      .then((res) => {
        if (alive) setUser(res.data)
      })
      .catch(() => {
        if (alive) clear()
      })
      .finally(() => {
        if (alive) setHydrating(false)
      })
    return () => {
      alive = false
    }
  }, [isAuthed, user, setUser, clear])

  if (hydrating) return <PageLoading />

  return (
    <BrowserRouter basename="/forum">
      <ScrollToTop />
      <Suspense fallback={<PageLoading label="载入页面" />}>
        <Routes>
          {/* 公开页面 */}
          <Route
            path="/login"
            element={
              <RedirectIfAuthed>
                <Login />
              </RedirectIfAuthed>
            }
          />
          <Route
            path="/register"
            element={
              <RedirectIfAuthed>
                <Register />
              </RedirectIfAuthed>
            }
          />

          {/* 布局包裹的页面 */}
          <Route element={<Layout />}>
            {/* 公开浏览 */}
            <Route path="/" element={<Home />} />
            <Route
              path="/circles"
              element={
                <RequireAuth>
                  <Circles />
                </RequireAuth>
              }
            />
            <Route
              path="/leaderboard"
              element={
                <RequireAuth>
                  <Leaderboard />
                </RequireAuth>
              }
            />
            <Route
              path="/user/:id"
              element={
                <RequireAuth>
                  <UserProfile />
                </RequireAuth>
              }
            />
            <Route path="/category/:id" element={<Category />} />
            <Route path="/post/:id" element={<PostDetail />} />

            {/* 需登录 */}
            <Route
              path="/post/new"
              element={
                <RequireAuth>
                  <PostEdit />
                </RequireAuth>
              }
            />
            <Route
              path="/post/:id/edit"
              element={
                <RequireAuth>
                  <PostEdit />
                </RequireAuth>
              }
            />
            {/* 兼容旧链接 */}
            <Route
              path="/post/edit/:id"
              element={
                <RequireAuth>
                  <PostEdit />
                </RequireAuth>
              }
            />
            <Route
              path="/profile"
              element={
                <RequireAuth>
                  <Profile />
                </RequireAuth>
              }
            />
            <Route
              path="/profile/favorites"
              element={
                <RequireAuth>
                  <Profile />
                </RequireAuth>
              }
            />
            <Route
              path="/profile/subscriptions"
              element={
                <RequireAuth>
                  <Profile />
                </RequireAuth>
              }
            />
            <Route
              path="/notifications"
              element={
                <RequireAuth>
                  <Notifications />
                </RequireAuth>
              }
            />
            <Route
              path="/chat"
              element={
                <RequireAuth>
                  <Chat />
                </RequireAuth>
              }
            />

            {/* 管理员 */}
            <Route
              path="/admin"
              element={
                <RequireAuth>
                  <RequireAdmin>
                    <Admin />
                  </RequireAdmin>
                </RequireAuth>
              }
            />

            {/* 404 */}
            <Route path="*" element={<NotFound />} />
          </Route>
        </Routes>
      </Suspense>
    </BrowserRouter>
  )
}
