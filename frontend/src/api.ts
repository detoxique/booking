export type Role = 'owner' | 'admin' | 'member'
export type Coworking = { id: string; name: string; description: string; address: string; plan: 'trial' | 'starter' | 'pro'; role: Role }
export type Room = { id: string; name: string; description: string; capacity: number; priceKopecks: number; restricted: boolean; createdAt: string }
export type Slot = { id: string; roomId: string; start: string; end: string }
export type Booking = { id: string; slotId: string; roomId?: string; startsAt?: string; endsAt?: string; priceKopecks?: number; userId: string; status: 'pending_payment' | 'active' | 'cancelled' | 'expired'; createdAt: string; paymentExpiresAt?: string }
export type Member = { userId: string; email: string; role: Role }
export type Invitation = { id: string; role: 'admin' | 'member'; expiresAt: string; accepted: boolean }
export type Dashboard = { rooms: number; members: number; activeBookings: number; revenueKopecks: number }
export type CalendarSlot = { id: string; roomId: string; roomName: string; startsAt: string; endsAt: string; status: 'free' | 'held' | 'booked' }
export type Payment = { id: string; status: 'succeeded' | 'failed'; amountKopecks: number; bookingId?: string; plan?: string }

const tokenKey = 'meetspace_token'
export const getToken = () => localStorage.getItem(tokenKey)
export const setToken = (token: string | null) => token ? localStorage.setItem(tokenKey, token) : localStorage.removeItem(tokenKey)

export async function api<T>(path: string, method = 'GET', body?: unknown, idempotencyKey?: string): Promise<T> {
  const headers: Record<string, string> = {}
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  if (getToken()) headers.Authorization = `Bearer ${getToken()}`
  if (idempotencyKey) headers['Idempotency-Key'] = idempotencyKey
  const response = await fetch(`/api${path}`, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) })
  const data = await response.json().catch(() => ({}))
  if (!response.ok) {
    const message = data?.error?.message || data?.message || `Ошибка ${response.status}`
    throw new Error(message)
  }
  return data as T
}

export const orgPath = (orgId: string, path: string) => `/coworkings/${orgId}${path}`
export const money = (kopecks: number) => new Intl.NumberFormat('ru-RU').format(kopecks / 100) + ' ₽'
export const dateTime = (iso: string) => new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit', timeZone: 'UTC' }).format(new Date(iso)) + ' UTC'
export const todayUTC = () => new Date().toISOString().slice(0, 10)
