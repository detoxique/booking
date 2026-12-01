import { useEffect, useMemo, useRef, useState } from 'react'
import type { FormEvent, ReactNode } from 'react'
import { Link, Navigate, Route, Routes, useNavigate, useParams } from 'react-router-dom'
import { QRCodeSVG } from 'qrcode.react'
import {
  ArrowUpRight, BadgeCheck, CalendarDays, Check, ChevronDown, Clock3, CreditCard,
  DoorOpen, LayoutDashboard, LockKeyhole, LogOut, MapPin, Menu, Plus, QrCode,
  ScanLine, ShieldCheck, Sparkles, Users, X,
} from 'lucide-react'
import {
  api, dateTime, getToken, money, orgPath, setToken, todayUTC,
  type Booking, type CalendarSlot, type Coworking, type Dashboard, type Invitation, type Member,
  type Payment, type Room, type Slot,
} from './api'

type Section = 'overview' | 'rooms' | 'team' | 'billing' | 'book' | 'my' | 'checkin' | 'bookings'
type WorkspaceProps = { org: Coworking; refreshOrg: () => void }

const plans = [
  { id: 'trial', name: 'Пробный', price: '0 ₽', units: '2 комнаты · 1 администратор', note: 'Для знакомства с платформой' },
  { id: 'starter', name: 'Старт', price: '2 990 ₽', units: '10 комнат · 3 администратора', note: 'Для растущего пространства' },
  { id: 'pro', name: 'Про', price: '7 990 ₽', units: '50 комнат · 10 администраторов', note: 'Для сети и больших площадок' },
] as const

function Brand({ light = false }: { light?: boolean }) {
  return <Link to="/" className={`brand ${light ? 'brand-light' : ''}`} aria-label="Meetspace, главная">
    <span className="brand-mark"><DoorOpen size={23} strokeWidth={2.6} /></span><span>meetspace<span className="brand-dot">.</span></span>
  </Link>
}

function ErrorMessage({ message }: { message: string }) { return message ? <div className="alert" role="alert">{message}</div> : null }
function Empty({ icon, title, text, action }: { icon: ReactNode; title: string; text: string; action?: ReactNode }) {
  return <div className="empty"><span className="empty-icon">{icon}</span><h3>{title}</h3><p>{text}</p>{action}</div>
}
function SectionTitle({ eyebrow, title, subtitle, action }: { eyebrow?: string; title: string; subtitle?: string; action?: ReactNode }) {
  return <div className="section-title"><div>{eyebrow && <span className="eyebrow">{eyebrow}</span>}<h1>{title}</h1>{subtitle && <p>{subtitle}</p>}</div>{action}</div>
}

function Landing() {
  return <div className="landing">
    <header className="topbar container"><Brand /><nav className="top-links"><a href="#features">Возможности</a><a href="#how">Как это работает</a><a href="#pricing">Тарифы</a></nav><div className="top-actions"><Link className="text-link" to="/login">Войти</Link><Link className="button button-dark" to="/register">Начать бесплатно</Link></div></header>
    <main>
      <section className="hero container"><div className="hero-copy"><span className="pill"><Sparkles size={15} /> Платформа для современных коворкингов</span><h1>Переговорные<br /><em>работают на вас.</em></h1><p>Бронирование, оплата и доступ по QR в одной системе. Управляйте пространством без таблиц, звонков и потерянных ключей.</p><div className="hero-actions"><Link className="button button-primary button-large" to="/register">Создать коворкинг <ArrowUpRight size={19} /></Link><a className="button button-ghost button-large" href="#how">Посмотреть, как работает</a></div><div className="hero-meta"><span><Check size={16} /> Пробный тариф</span><span><Check size={16} /> Без внешних интеграций</span></div></div><HeroVisual /></section>
      <section id="features" className="features-section"><div className="container"><div className="feature-intro"><span className="eyebrow">Одна платформа, все процессы</span><h2>Пространство под контролем.<br />Для команды и гостей.</h2><p>Каждый шаг — от поиска свободной комнаты до входа — связан с одним бронированием.</p></div><div className="feature-grid"><Feature icon={<CalendarDays />} number="01" title="Календарь без накладок" text="Свободные слоты обновляются автоматически. Один слот — одна активная бронь." /><Feature icon={<CreditCard />} number="02" title="Оплата в сценарии" text="Гость подтверждает бронирование оплатой. В демонстрации используется безопасный мок." /><Feature icon={<QrCode />} number="03" title="Вход по QR" text="После оплаты появляется цифровой пропуск, который проверяется в нужное время." /><Feature icon={<ShieldCheck />} number="04" title="Права под контролем" text="Открывайте комнаты всем или только приглашённым участникам пространства." /></div></div></section>
      <section id="how" className="workflow-section container"><div className="workflow-copy"><span className="eyebrow">Как это работает</span><h2>От свободного слота<br />до открытой двери.</h2><p>Простой путь для посетителя и прозрачная картина для владельца.</p><div className="step"><span>1</span><div><h3>Настройте пространство</h3><p>Добавьте комнаты, расписание, цену и команду.</p></div></div><div className="step"><span>2</span><div><h3>Принимайте брони</h3><p>Участники выбирают время в календаре и подтверждают оплату.</p></div></div><div className="step"><span>3</span><div><h3>Проверяйте доступ</h3><p>QR-пропуск работает только для действующей брони и разрешённой комнаты.</p></div></div></div><div className="workflow-card"><div className="workflow-card-top"><span className="mini-label">ПРИМЕР БРОНИРОВАНИЯ</span><span className="state active"><span /> Подтверждено</span></div><h3>Переговорная «Фокус»</h3><p><MapPin size={16} /> Пространство на Тверской</p><div className="workflow-time"><CalendarDays size={20} /><div><strong>12 декабря, 10:00–10:30</strong><span>Время указано в UTC</span></div></div><div className="workflow-qr"><QrCode size={110} strokeWidth={1.3} /><div><strong>Ваш пропуск готов</strong><span>Покажите QR на входе за 10 минут до начала встречи</span></div></div></div></section>
      <section id="pricing" className="pricing-section"><div className="container"><div className="pricing-heading"><span className="eyebrow">Тарифы</span><h2>Начните с малого.<br />Масштабируйтесь спокойно.</h2><p>Цены показаны для демонстрационной SaaS-модели. Оплата тарифа в лабораторном прототипе — моковая.</p></div><div className="pricing-grid">{plans.map((plan) => <div className={`pricing-card ${plan.id === 'starter' ? 'featured' : ''}`} key={plan.id}><div className="pricing-top"><span>{plan.name}</span>{plan.id === 'starter' && <span className="tag">Популярный</span>}</div><strong>{plan.price}</strong><small>{plan.id === 'trial' ? 'бесплатно' : 'за демонстрационный период'}</small><p>{plan.note}</p><div className="pricing-units"><Check size={17} /> {plan.units}</div><Link className={`button ${plan.id === 'starter' ? 'button-primary' : 'button-outline'}`} to="/register">Выбрать тариф</Link></div>)}</div></div></section>
      <section className="final-cta container"><div><span className="eyebrow">Начните сегодня</span><h2>Место для встреч.<br />Система для роста.</h2></div><Link className="button button-light button-large" to="/register">Создать пространство <ArrowUpRight size={19} /></Link></section>
    </main><footer className="footer container"><Brand /><span>Лабораторный SaaS-прототип · Meetspace</span><span>Бронирование переговорных комнат</span></footer>
  </div>
}

function HeroVisual() {
  const days = ['ПН', 'ВТ', 'СР', 'ЧТ', 'ПТ']
  return <div className="hero-visual"><div className="visual-orbit orbit-one" /><div className="visual-orbit orbit-two" /><div className="mock-app"><div className="mock-sidebar"><div className="mock-logo" /><span /><span /><span /><span /></div><div className="mock-main"><div className="mock-header"><div><small>ПРОСТРАНСТВО / КАЛЕНДАРЬ</small><strong>Сегодня в переговорных</strong></div><span className="mock-avatar">М</span></div><div className="mock-week">{days.map((day, i) => <div className={i === 2 ? 'selected' : ''} key={day}><small>{day}</small><strong>{9 + i}</strong></div>)}</div><div className="mock-timeline"><span>09:00</span><div className="mock-line" /><span>10:00</span><div className="mock-line" /><span>11:00</span><div className="mock-line" /><span>12:00</span></div><div className="mock-event event-one"><span className="event-dot" /><strong>Комната «Фокус»</strong><small>09:30 — 10:30 · Оплачено</small></div><div className="mock-event event-two"><span className="event-dot" /><strong>Комната «Диалог»</strong><small>11:00 — 12:00 · Свободно</small></div></div></div><div className="floating-card"><span className="floating-icon"><QrCode size={23} /></span><div><strong>Доступ открыт</strong><small>QR-пропуск активен</small></div><span className="floating-check"><Check size={15} /></span></div><span className="visual-caption">БРОНИРОВАНИЕ · ОПЛАТА · ДОСТУП</span></div>
}
function Feature({ icon, number, title, text }: { icon: ReactNode; number: string; title: string; text: string }) { return <article className="feature-card"><div className="feature-card-top"><span className="feature-icon">{icon}</span><span>{number}</span></div><h3>{title}</h3><p>{text}</p></article> }

function AuthPage({ mode, onAuth }: { mode: 'login' | 'register'; onAuth: (token: string) => void }) {
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [created, setCreated] = useState(false)
  async function completeAuth(value: string) {
    onAuth(value)
    const pending = sessionStorage.getItem('meetspace_invite')
    if (pending) {
      sessionStorage.removeItem('meetspace_invite')
      try {
        const { coworkingId } = await api<{ coworkingId: string }>('/invitations/accept', 'POST', { token: pending })
        navigate(`/app/${coworkingId}/book`)
        return
      } catch {
        navigate(`/join/${pending}`)
        return
      }
    }
    navigate('/app')
  }
  async function submit(event: FormEvent) {
    event.preventDefault(); setError(''); setBusy(true)
    try {
      if (mode === 'register' && !created) {
        await api('/auth/register', 'POST', { email, password, role: 'user' })
        setCreated(true)
      }
      const { token } = await api<{ token: string }>('/auth/login', 'POST', { email, password })
      await completeAuth(token)
    } catch (e) { setError((e as Error).message) } finally { setBusy(false) }
  }
  async function demo(role: 'admin' | 'user') {
    setError(''); setBusy(true)
    try { const { token } = await api<{ token: string }>('/auth/demo', 'POST', { role }); await completeAuth(token) }
    catch (e) { setError((e as Error).message) } finally { setBusy(false) }
  }
  return <div className="auth-layout"><div className="auth-aside"><Brand light /><div><span className="eyebrow">ПРОСТРАНСТВО ДЛЯ ЛУЧШИХ ВСТРЕЧ</span><h1>Каждая встреча начинается просто.</h1><p>Календарь, оплата и цифровой доступ в одном месте.</p></div><div className="auth-aside-bottom"><span className="auth-symbol">✳</span> Meetspace · лабораторный прототип</div></div><div className="auth-panel"><div className="auth-card"><span className="eyebrow">ДОБРО ПОЖАЛОВАТЬ</span><h1>{mode === 'login' ? 'С возвращением' : 'Создайте аккаунт'}</h1><p>{mode === 'login' ? 'Войдите, чтобы продолжить работу с пространством.' : 'Первый шаг к своему цифровому коворкингу.'}</p><form onSubmit={submit}><label>Email<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} placeholder="name@example.com" required /></label><label>Пароль<input type="password" value={password} onChange={(e) => setPassword(e.target.value)} placeholder="Не менее 6 символов" required minLength={6} /></label><ErrorMessage message={error} /><button className="button button-primary button-full" disabled={busy}>{busy ? 'Подождите…' : mode === 'login' ? 'Войти' : 'Зарегистрироваться'}</button></form><p className="auth-switch">{mode === 'login' ? 'Ещё нет аккаунта?' : 'Уже есть аккаунт?'} <Link to={mode === 'login' ? '/register' : '/login'}>{mode === 'login' ? 'Зарегистрироваться' : 'Войти'}</Link></p><div className="auth-divider"><span>или посмотреть демо</span></div><div className="demo-buttons"><button className="button button-outline" disabled={busy} onClick={() => demo('admin')}>Кабинет владельца</button><button className="button button-outline" disabled={busy} onClick={() => demo('user')}>Кабинет участника</button></div><small className="auth-note">Демо работает с тестовым коворкингом и моковой оплатой.</small></div></div></div>
}

function WorkspaceChooser({ onLogout }: { onLogout: () => void }) {
  const navigate = useNavigate()
  const [items, setItems] = useState<Coworking[]>([])
  const [name, setName] = useState('')
  const [address, setAddress] = useState('')
  const [invite, setInvite] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  useEffect(() => { api<{ coworkings: Coworking[] }>('/coworkings').then((r) => setItems(r.coworkings)).catch((e) => setError(e.message)).finally(() => setLoading(false)) }, [])
  async function create(event: FormEvent) {
    event.preventDefault(); setError('')
    try { const { coworking } = await api<{ coworking: Coworking }>('/coworkings', 'POST', { name, address }); navigate(`/app/${coworking.id}/overview`) }
    catch (e) { setError((e as Error).message) }
  }
  async function join(event: FormEvent) {
    event.preventDefault(); setError('')
    try { const { coworkingId } = await api<{ coworkingId: string }>('/invitations/accept', 'POST', { token: invite.trim() }); navigate(`/app/${coworkingId}/book`) }
    catch (e) { setError((e as Error).message) }
  }
  return <div className="chooser"><header className="chooser-header container"><Brand /><button className="button button-ghost" onClick={onLogout}><LogOut size={17} /> Выйти</button></header><main className="container chooser-main"><span className="eyebrow">ВАШИ ПРОСТРАНСТВА</span><h1>Куда сегодня?</h1><p>Выберите коворкинг или создайте новое пространство.</p><ErrorMessage message={error} />{loading ? <div className="loading">Загружаем пространства…</div> : <div className="chooser-grid">{items.map((item) => <button className="workspace-card" key={item.id} onClick={() => navigate(`/app/${item.id}/${item.role === 'member' ? 'book' : 'overview'}`)}><span className="workspace-icon"><DoorOpen size={27} /></span><span className="workspace-role">{item.role === 'owner' ? 'Владелец' : item.role === 'admin' ? 'Администратор' : 'Участник'}</span><strong>{item.name}</strong><small>{item.address || 'Адрес не указан'}</small><span className="workspace-open">Открыть <ArrowUpRight size={17} /></span></button>)}</div>}<div className="chooser-actions"><form className="form-card" onSubmit={create}><span className="form-icon"><Plus size={19} /></span><h2>Создать коворкинг</h2><p>Начните с пробного тарифа и настройте комнаты.</p><label>Название<input value={name} onChange={(e) => setName(e.target.value)} placeholder="Например, Пространство 21" required /></label><label>Адрес<input value={address} onChange={(e) => setAddress(e.target.value)} placeholder="Город, улица" /></label><button className="button button-primary">Создать пространство</button></form><form className="form-card" onSubmit={join}><span className="form-icon mint"><Users size={19} /></span><h2>Принять приглашение</h2><p>Вставьте код, который прислал владелец или администратор.</p><label>Код приглашения<input value={invite} onChange={(e) => setInvite(e.target.value)} placeholder="Вставьте код" required /></label><button className="button button-outline">Присоединиться</button></form></div></main></div>
}

function JoinPage({ onLogin }: { onLogin: () => void }) {
  const { token } = useParams()
  const navigate = useNavigate()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  async function accept() {
    if (!getToken()) { sessionStorage.setItem('meetspace_invite', token || ''); onLogin(); return }
    setBusy(true); setError('')
    try { const { coworkingId } = await api<{ coworkingId: string }>('/invitations/accept', 'POST', { token }); navigate(`/app/${coworkingId}/book`) }
    catch (e) { setError((e as Error).message) } finally { setBusy(false) }
  }
  return <div className="join-page"><Brand /><div className="join-card"><span className="form-icon mint"><Users /></span><h1>Вас пригласили в коворкинг</h1><p>Примите приглашение, чтобы получить доступ к комнатам и бронированию.</p><ErrorMessage message={error} /><button className="button button-primary" onClick={accept} disabled={busy}>{getToken() ? 'Принять приглашение' : 'Войти и принять'}</button></div></div>
}

function WorkspaceShell({ onLogout }: { onLogout: () => void }) {
  const { orgId = '', section = 'overview' } = useParams()
  const navigate = useNavigate()
  const [orgs, setOrgs] = useState<Coworking[]>([])
  const [error, setError] = useState('')
  const [menuOpen, setMenuOpen] = useState(false)
  const [reload, setReload] = useState(0)
  const [loaded, setLoaded] = useState(false)
  useEffect(() => { setLoaded(false); api<{ coworkings: Coworking[] }>('/coworkings').then((r) => setOrgs(r.coworkings)).catch((e) => setError(e.message)).finally(() => setLoaded(true)) }, [reload])
  const org = orgs.find((item) => item.id === orgId)
  const isManager = org?.role === 'owner' || org?.role === 'admin'
  const sections: { id: Section; title: string; icon: ReactNode }[] = isManager ? [
    { id: 'overview', title: 'Обзор', icon: <LayoutDashboard size={19} /> },
    { id: 'rooms', title: 'Комнаты', icon: <DoorOpen size={19} /> },
    { id: 'bookings', title: 'Бронирования', icon: <CalendarDays size={19} /> },
    { id: 'team', title: 'Команда и права', icon: <Users size={19} /> },
    { id: 'checkin', title: 'Проверка QR', icon: <ScanLine size={19} /> },
    ...(org?.role === 'owner' ? [{ id: 'billing' as Section, title: 'Тариф и оплата', icon: <CreditCard size={19} /> }] : []),
  ] : [
    { id: 'book', title: 'Забронировать', icon: <CalendarDays size={19} /> },
    { id: 'my', title: 'Мои брони', icon: <QrCode size={19} /> },
  ]
  const selected: Section = sections.some((item) => item.id === section) ? section as Section : sections[0].id
  if (error) return <div className="fatal"><ErrorMessage message={error} /><Link to="/app">К пространствам</Link></div>
  if (!org) return loaded ? <Navigate to="/app" replace /> : <div className="loading full">Загружаем коворкинг…</div>
  return <div className="app-shell"><aside className={`sidebar ${menuOpen ? 'open' : ''}`}><div className="sidebar-top"><Brand /><button className="mobile-close icon-button" onClick={() => setMenuOpen(false)}><X size={20} /></button></div><button className="org-switch" onClick={() => navigate('/app')}><span className="org-initial">{org.name.slice(0, 1)}</span><span><strong>{org.name}</strong><small>{org.role === 'owner' ? 'Владелец' : org.role === 'admin' ? 'Администратор' : 'Участник'}</small></span><ChevronDown size={16} /></button><div className="sidebar-label">РАБОЧЕЕ ПРОСТРАНСТВО</div><nav className="side-nav">{sections.map((item) => <Link key={item.id} to={`/app/${org.id}/${item.id}`} onClick={() => setMenuOpen(false)} className={selected === item.id ? 'active' : ''}>{item.icon}<span>{item.title}</span></Link>)}</nav><div className="sidebar-bottom"><div className="plan-badge"><Sparkles size={17} /><div><strong>Тариф «{org.plan === 'trial' ? 'Пробный' : org.plan === 'starter' ? 'Старт' : 'Про'}»</strong><small>{org.role === 'owner' ? 'Управлять подпиской' : 'Рабочее пространство'}</small></div></div><button className="side-logout" onClick={onLogout}><LogOut size={18} /> Выйти</button></div></aside>{menuOpen && <div className="mobile-backdrop" onClick={() => setMenuOpen(false)} />}<div className="app-content"><header className="app-topbar"><button className="mobile-menu icon-button" onClick={() => setMenuOpen(true)}><Menu size={22} /></button><div className="breadcrumb">Пространство <span>/</span> <strong>{org.name}</strong></div><div className="topbar-right"><span className="utc-badge"><Clock3 size={15} /> Время UTC</span><span className="user-avatar">{org.role.slice(0, 1).toUpperCase()}</span></div></header><main className="app-main"><WorkspaceContent section={selected} org={org} refreshOrg={() => setReload((n) => n + 1)} /></main></div></div>
}

function WorkspaceContent({ section, org, refreshOrg }: WorkspaceProps & { section: Section }) {
  if (section === 'overview') return <Overview org={org} refreshOrg={refreshOrg} />
  if (section === 'rooms') return <RoomsPage org={org} refreshOrg={refreshOrg} />
  if (section === 'team') return <TeamPage org={org} refreshOrg={refreshOrg} />
  if (section === 'billing') return <BillingPage org={org} refreshOrg={refreshOrg} />
  if (section === 'book') return <BookPage org={org} refreshOrg={refreshOrg} />
  if (section === 'my') return <MyBookings org={org} refreshOrg={refreshOrg} />
  if (section === 'checkin') return <CheckinPage org={org} refreshOrg={refreshOrg} />
  return <AdminBookings org={org} refreshOrg={refreshOrg} />
}

function Overview({ org }: WorkspaceProps) {
  const [data, setData] = useState<Dashboard | null>(null)
  const [rooms, setRooms] = useState<Room[]>([])
  const [error, setError] = useState('')
  useEffect(() => { Promise.all([api<{ dashboard: Dashboard }>(orgPath(org.id, '/dashboard')), api<{ rooms: Room[] }>(orgPath(org.id, '/rooms/list'))]).then(([a, b]) => { setData(a.dashboard); setRooms(b.rooms) }).catch((e) => setError(e.message)) }, [org.id])
  return <><SectionTitle eyebrow="ОБЗОР ПРОСТРАНСТВА" title={`Здравствуйте, ${org.name}`} subtitle="Всё важное о вашем коворкинге в одном месте." /><ErrorMessage message={error} /><div className="stats-grid"><Stat icon={<DoorOpen />} label="Комнат" value={data?.rooms ?? '—'} /><Stat icon={<Users />} label="Участников" value={data?.members ?? '—'} /><Stat icon={<CalendarDays />} label="Активных броней" value={data?.activeBookings ?? '—'} /><Stat icon={<CreditCard />} label="Оплачено за брони" value={data ? money(data.revenueKopecks) : '—'} /></div><div className="content-grid"><div className="panel"><div className="panel-heading"><div><span className="eyebrow">ПРОСТРАНСТВО</span><h2>Комнаты</h2></div><Link to={`/app/${org.id}/rooms`} className="inline-link">Управлять <ArrowUpRight size={17} /></Link></div>{rooms.length ? rooms.slice(0, 4).map((room) => <div className="list-row" key={room.id}><span className="list-icon"><DoorOpen size={19} /></span><div><strong>{room.name}</strong><small>{room.capacity} мест · {money(room.priceKopecks)} / слот</small></div><span className={`soft-tag ${room.restricted ? 'purple' : ''}`}>{room.restricted ? 'Закрыта' : 'Открыта'}</span></div>) : <Empty icon={<DoorOpen />} title="Пока нет комнат" text="Добавьте первую переговорную, чтобы начать бронирование." />}</div><div className="panel accent-panel"><span className="eyebrow">ДЛЯ ВЛАДЕЛЬЦА</span><h2>Ваше пространство готово расти</h2><p>Добавьте комнаты и пригласите команду. Участники смогут бронировать слоты и получать цифровой пропуск после оплаты.</p><div className="accent-links"><Link className="button button-dark" to={`/app/${org.id}/rooms`}>Добавить комнату</Link><Link className="button button-white" to={`/app/${org.id}/team`}>Пригласить команду</Link></div><div className="accent-decoration"><DoorOpen size={130} strokeWidth={0.8} /></div></div></div></>
}
function Stat({ icon, label, value }: { icon: ReactNode; label: string; value: string | number }) { return <div className="stat"><span className="stat-icon">{icon}</span><span>{label}</span><strong>{value}</strong></div> }

function RoomsPage({ org }: WorkspaceProps) {
  const [rooms, setRooms] = useState<Room[]>([])
  const [members, setMembers] = useState<Member[]>([])
  const [selected, setSelected] = useState<string | null>(null)
  const [access, setAccess] = useState<string[]>([])
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [capacity, setCapacity] = useState(6)
  const [price, setPrice] = useState(1000)
  const [days, setDays] = useState<number[]>([1, 2, 3, 4, 5])
  const [startTime, setStartTime] = useState('09:00')
  const [endTime, setEndTime] = useState('18:00')
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  async function load() {
    const [a, b] = await Promise.all([api<{ rooms: Room[] }>(orgPath(org.id, '/rooms/list')), api<{ members: Member[] }>(orgPath(org.id, '/members'))])
    setRooms(a.rooms); setMembers(b.members)
  }
  useEffect(() => { load().catch((e) => setError(e.message)) }, [org.id])
  useEffect(() => { if (!selected) return; api<{ userIds: string[] }>(orgPath(org.id, `/rooms/${selected}/access`)).then((r) => setAccess(r.userIds)).catch((e) => setError(e.message)) }, [selected, org.id])
  async function action(work: () => Promise<unknown>, success: string) { setBusy(true); setError(''); setNotice(''); try { await work(); await load(); setNotice(success) } catch (e) { setError((e as Error).message) } finally { setBusy(false) } }
  async function createRoom(event: FormEvent) { event.preventDefault(); await action(async () => { const { room } = await api<{ room: Room }>(orgPath(org.id, '/rooms/create'), 'POST', { name, description, capacity }); setName(''); setDescription(''); setSelected(room.id) }, 'Комната добавлена. Настройте расписание.') }
  async function schedule(event: FormEvent) { event.preventDefault(); if (!selected) return; await action(() => api(orgPath(org.id, `/rooms/${selected}/schedule/create`), 'POST', { daysOfWeek: days, startTime, endTime }), 'Расписание создано, свободные слоты доступны для бронирования.') }
  async function changePolicy(room: Room) { await action(() => api(orgPath(org.id, `/rooms/${room.id}/access-policy`), 'PUT', { restricted: !room.restricted }), room.restricted ? 'Комната открыта всем участникам.' : 'Комната доступна только по разрешению.') }
  async function changeGrant(userID: string) { if (!selected) return; const granted = access.includes(userID); await action(() => api(orgPath(org.id, `/rooms/${selected}/access/${userID}`), granted ? 'DELETE' : 'PUT'), granted ? 'Доступ отозван.' : 'Доступ выдан.'); setAccess((prev) => granted ? prev.filter((id) => id !== userID) : [...prev, userID]) }
  async function savePrice(event: FormEvent) { event.preventDefault(); if (!selected) return; await action(() => api(orgPath(org.id, `/rooms/${selected}/price`), 'PUT', { priceKopecks: Math.round(price * 100) }), 'Стоимость слота сохранена.') }
  const room = rooms.find((item) => item.id === selected)
  return <><SectionTitle eyebrow="УПРАВЛЕНИЕ ПРОСТРАНСТВОМ" title="Комнаты" subtitle="Создавайте переговорные, настраивайте время и правила доступа." action={<span className="count-badge">{rooms.length} комнат</span>} /><ErrorMessage message={error} />{notice && <div className="success-alert"><Check size={17} />{notice}</div>}<div className="content-grid rooms-layout"><div><div className="panel room-list-panel"><div className="panel-heading"><h2>Все комнаты</h2></div>{rooms.length ? rooms.map((item) => <button key={item.id} className={`room-list-item ${selected === item.id ? 'selected' : ''}`} onClick={() => { setSelected(item.id); setPrice(item.priceKopecks / 100) }}><span className="list-icon"><DoorOpen size={21} /></span><span><strong>{item.name}</strong><small>{item.capacity} мест · {money(item.priceKopecks)} / 30 мин</small></span><span className={`soft-tag ${item.restricted ? 'purple' : ''}`}>{item.restricted ? 'По доступу' : 'Открыта'}</span></button>) : <Empty icon={<DoorOpen />} title="Комнат пока нет" text="Создайте первую комнату справа." />}</div>{room && <div className="panel room-settings"><div className="panel-heading"><div><span className="eyebrow">НАСТРОЙКИ</span><h2>{room.name}</h2></div></div><div className="settings-row"><div><strong>Ограниченный доступ</strong><p>Бронировать смогут только участники с разрешением.</p></div><button className={`toggle ${room.restricted ? 'on' : ''}`} role="switch" aria-checked={room.restricted} aria-label="Ограничить доступ" onClick={() => changePolicy(room)} disabled={busy}><span /></button></div><form className="settings-row" onSubmit={savePrice}><div><strong>Стоимость слота</strong><p>Цена за 30 минут бронирования.</p></div><div className="inline-form"><input type="number" min="1" max="100000" value={price} onChange={(e) => setPrice(Number(e.target.value))} /><button className="button button-dark" disabled={busy}>Сохранить</button></div></form><div className="settings-access"><strong>Кому доступна комната</strong><p>Права действуют для закрытой комнаты и проверяются при входе.</p>{members.filter((m) => m.role === 'member').length ? members.filter((m) => m.role === 'member').map((member) => <div className="member-check" key={member.userId}><span className="member-avatar">{(member.email || 'У').slice(0, 1).toUpperCase()}</span><div><strong>{member.email || 'Демо-участник'}</strong><small>{member.userId.slice(0, 8)}…</small></div><button className={`button button-small ${access.includes(member.userId) ? 'button-outline' : 'button-dark'}`} onClick={() => changeGrant(member.userId)}>{access.includes(member.userId) ? 'Отозвать' : 'Разрешить'}</button></div>) : <p className="subtle">Пригласите участников в разделе «Команда и права».</p>}</div></div>}</div><div><form className="panel form-panel" onSubmit={createRoom}><span className="eyebrow">НОВАЯ ПЕРЕГОВОРНАЯ</span><h2>Добавить комнату</h2><label>Название<input value={name} onChange={(e) => setName(e.target.value)} placeholder="Например, Фокус" required /></label><label>Описание<input value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Для встреч небольшой команды" /></label><label>Вместимость<input type="number" min="1" max="100" value={capacity} onChange={(e) => setCapacity(Number(e.target.value))} required /></label><button className="button button-primary button-full" disabled={busy}><Plus size={17} /> Добавить комнату</button></form>{room && <form className="panel form-panel schedule-panel" onSubmit={schedule}><span className="eyebrow">ДОСТУПНОСТЬ</span><h2>Расписание</h2><p>Расписание создаётся один раз для каждой комнаты.</p><div className="day-picker">{['Пн','Вт','Ср','Чт','Пт','Сб','Вс'].map((day, index) => <button type="button" className={days.includes(index + 1) ? 'selected' : ''} key={day} onClick={() => setDays((prev) => prev.includes(index + 1) ? prev.filter((n) => n !== index + 1) : [...prev, index + 1])}>{day}</button>)}</div><div className="two-inputs"><label>С<input type="time" value={startTime} onChange={(e) => setStartTime(e.target.value)} /></label><label>До<input type="time" value={endTime} onChange={(e) => setEndTime(e.target.value)} /></label></div><button className="button button-outline button-full" disabled={busy || !days.length}>Создать расписание</button></form>}</div></div></>
}

function TeamPage({ org }: WorkspaceProps) {
  const [members, setMembers] = useState<Member[]>([])
  const [invites, setInvites] = useState<Invitation[]>([])
  const [inviteRole, setInviteRole] = useState<'admin' | 'member'>('member')
  const [link, setLink] = useState('')
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  useEffect(() => { Promise.all([api<{ members: Member[] }>(orgPath(org.id, '/members')), api<{ invitations: Invitation[] }>(orgPath(org.id, '/invitations'))]).then(([a, b]) => { setMembers(a.members); setInvites(b.invitations) }).catch((e) => setError(e.message)) }, [org.id])
  async function invite() {
    setError(''); setNotice('')
    try { const { token, invitation } = await api<{ token: string; invitation: Invitation }>(orgPath(org.id, '/invitations'), 'POST', { role: inviteRole }); setLink(`${location.origin}/join/${token}`); setInvites((prev) => [invitation, ...prev]); setNotice('Приглашение создано. Скопируйте ссылку.') }
    catch (e) { setError((e as Error).message) }
  }
  return <><SectionTitle eyebrow="ЛЮДИ И ДОСТУП" title="Команда и права" subtitle="Приглашайте сотрудников и участников, управляйте доступом к комнатам." /><ErrorMessage message={error} />{notice && <div className="success-alert"><Check size={17} />{notice}</div>}<div className="content-grid"><div className="panel"><div className="panel-heading"><h2>Участники</h2><span className="count-badge">{members.length}</span></div>{members.map((member) => <div className="list-row" key={member.userId}><span className="member-avatar">{(member.email || member.role).slice(0,1).toUpperCase()}</span><div><strong>{member.email || `Демо-${member.role}`}</strong><small>{member.userId}</small></div><span className="soft-tag">{member.role === 'owner' ? 'Владелец' : member.role === 'admin' ? 'Администратор' : 'Участник'}</span></div>)}</div><div><div className="panel form-panel"><span className="eyebrow">ПРИГЛАШЕНИЕ</span><h2>Добавить человека</h2><p>Ссылка действует 7 дней и может быть использована один раз.</p><label>Роль<select value={inviteRole} onChange={(e) => setInviteRole(e.target.value as 'admin' | 'member')}><option value="member">Участник</option>{org.role === 'owner' && <option value="admin">Администратор</option>}</select></label><button className="button button-primary button-full" onClick={invite}><Plus size={17} /> Создать приглашение</button>{link && <div className="invite-link"><input readOnly value={link} aria-label="Ссылка приглашения" /><button className="button button-dark" onClick={() => { navigator.clipboard.writeText(link).then(() => setNotice('Ссылка скопирована.')).catch(() => setNotice('Скопируйте ссылку из поля.')) }}>Копировать</button></div>}</div><div className="panel invite-history"><h2>Последние приглашения</h2>{invites.length ? invites.map((item) => <div className="list-row" key={item.id}><span className="list-icon"><Users size={18} /></span><div><strong>{item.role === 'admin' ? 'Администратор' : 'Участник'}</strong><small>До {dateTime(item.expiresAt)}</small></div><span className={`soft-tag ${item.accepted ? '' : 'purple'}`}>{item.accepted ? 'Принято' : 'Ожидает'}</span></div>) : <p className="subtle">Приглашений пока нет.</p>}</div></div></div></>
}

function BillingPage({ org, refreshOrg }: WorkspaceProps) {
  const [payments, setPayments] = useState<Payment[]>([])
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  useEffect(() => { api<{ payments: Payment[] }>(orgPath(org.id, '/subscription/payments')).then((r) => setPayments(r.payments)).catch((e) => setError(e.message)) }, [org.id])
  async function pay(plan: 'starter' | 'pro', outcome: 'success' | 'fail') {
    setBusy(true); setError(''); setNotice('')
    try { const { payment } = await api<{ payment: Payment }>(orgPath(org.id, '/subscription/pay'), 'POST', { plan, outcome }, crypto.randomUUID()); setPayments((prev) => [payment, ...prev]); refreshOrg(); setNotice(outcome === 'success' ? 'Тариф обновлён.' : 'Моковая оплата отклонена, тариф не изменился.') }
    catch (e) { setError((e as Error).message) } finally { setBusy(false) }
  }
  return <><SectionTitle eyebrow="ПОДПИСКА SAAS" title="Тариф и оплата" subtitle="Выбирайте возможности под размер вашего коворкинга. Все платежи здесь демонстрационные." /><ErrorMessage message={error} />{notice && <div className="success-alert"><Check size={17} />{notice}</div>}<div className="current-plan"><span className="form-icon"><Sparkles size={20} /></span><div><span className="eyebrow">ТЕКУЩИЙ ТАРИФ</span><strong>{plans.find((p) => p.id === org.plan)?.name}</strong></div><span className="soft-tag">Активен</span></div><div className="billing-grid">{plans.map((plan) => <div className={`billing-card ${org.plan === plan.id ? 'current' : ''}`} key={plan.id}><div className="billing-top"><h2>{plan.name}</h2>{org.plan === plan.id && <BadgeCheck size={21} />}</div><strong>{plan.price}</strong><p>{plan.units}</p>{plan.id === 'trial' ? <span className="subtle">Включён для новых пространств</span> : <><button className="button button-primary button-full" disabled={busy || org.plan === plan.id} onClick={() => pay(plan.id, 'success')}>{org.plan === plan.id ? 'Текущий тариф' : 'Оплатить тестово'}</button>{org.plan !== plan.id && <button className="text-button" disabled={busy} onClick={() => pay(plan.id, 'fail')}>Проверить отказ оплаты</button>}</>}</div>)}</div><div className="panel payments-panel"><h2>История платежей</h2>{payments.length ? payments.map((payment) => <div className="list-row" key={payment.id}><span className="list-icon"><CreditCard size={19} /></span><div><strong>Тариф «{payment.plan === 'starter' ? 'Старт' : 'Про'}»</strong><small>Моковая оплата подписки</small></div><span className={payment.status === 'succeeded' ? 'state active' : 'state failed'}>{payment.status === 'succeeded' ? 'Успешно' : 'Отклонено'}</span><strong>{money(payment.amountKopecks)}</strong></div>) : <p className="subtle">Платежей пока нет.</p>}</div></>
}

function BookPage({ org }: WorkspaceProps) {
  const navigate = useNavigate()
  const [rooms, setRooms] = useState<Room[]>([])
  const [roomId, setRoomId] = useState('')
  const [date, setDate] = useState(todayUTC())
  const [slots, setSlots] = useState<Slot[]>([])
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const nextDays = useMemo(() => Array.from({ length: 7 }, (_, index) => { const d = new Date(todayUTC() + 'T12:00:00Z'); d.setUTCDate(d.getUTCDate() + index); return d.toISOString().slice(0, 10) }), [])
  useEffect(() => { api<{ rooms: Room[] }>(orgPath(org.id, '/rooms/list')).then((r) => { setRooms(r.rooms); setRoomId((old) => old || r.rooms[0]?.id || '') }).catch((e) => setError(e.message)) }, [org.id])
  useEffect(() => { if (!roomId) return; setError(''); api<{ slots: Slot[] }>(orgPath(org.id, `/rooms/${roomId}/slots/list?date=${date}`)).then((r) => setSlots(r.slots || [])).catch((e) => setError(e.message)) }, [org.id, roomId, date])
  async function reserve(slotId: string) {
    setBusy(true); setError('')
    try { await api(orgPath(org.id, '/bookings/create'), 'POST', { slotId }); navigate(`/app/${org.id}/my`) }
    catch (e) { setError((e as Error).message) } finally { setBusy(false) }
  }
  const selectedRoom = rooms.find((r) => r.id === roomId)
  const futureSlots = slots.filter((slot) => new Date(slot.start).getTime() > Date.now())
  return <><SectionTitle eyebrow="НАЙДИТЕ ВРЕМЯ ДЛЯ ВСТРЕЧИ" title="Забронировать комнату" subtitle="Выберите переговорную, день и свободный получасовой слот." /><ErrorMessage message={error} /><div className="booking-layout"><div className="panel booking-rooms"><h2>Переговорные</h2>{rooms.length ? rooms.map((room) => <button className={`book-room ${room.id === roomId ? 'selected' : ''}`} key={room.id} onClick={() => setRoomId(room.id)}><span className="room-art"><DoorOpen size={28} /></span><span><strong>{room.name}</strong><small>{room.capacity} мест · {money(room.priceKopecks)} / 30 мин</small><em>{room.restricted ? <><LockKeyhole size={13} /> По разрешению</> : <><Check size={13} /> Открыта участникам</>}</em></span></button>) : <Empty icon={<DoorOpen />} title="Комнат пока нет" text="Администратор ещё не добавил переговорные." />}</div><div className="panel booking-calendar"><div className="panel-heading"><div><span className="eyebrow">ВЫБЕРИТЕ ВРЕМЯ</span><h2>{selectedRoom?.name || 'Переговорная'}</h2></div><span className="soft-tag">UTC</span></div><div className="calendar-days">{nextDays.map((day) => { const parsed = new Date(day + 'T12:00:00Z'); return <button key={day} className={date === day ? 'selected' : ''} onClick={() => setDate(day)}><small>{new Intl.DateTimeFormat('ru-RU', { weekday: 'short', timeZone: 'UTC' }).format(parsed)}</small><strong>{parsed.getUTCDate()}</strong></button> })}</div><div className="calendar-date"><CalendarDays size={18} /> {new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' }).format(new Date(date + 'T12:00:00Z'))}</div>{futureSlots.length ? <div className="slots-grid">{futureSlots.map((slot) => <button key={slot.id} disabled={busy} onClick={() => reserve(slot.id)}><Clock3 size={16} /><strong>{new Date(slot.start).toISOString().slice(11, 16)}</strong><small>{money(selectedRoom?.priceKopecks || 100000)}</small></button>)}</div> : <Empty icon={<CalendarDays />} title="Свободных слотов нет" text="Выберите другой день или переговорную." />}<p className="booking-hint"><ShieldCheck size={17} /> Слот удерживается 15 минут. QR-пропуск доступен после тестовой оплаты.</p></div></div></>
}

function MyBookings({ org }: WorkspaceProps) {
  const [bookings, setBookings] = useState<Booking[]>([])
  const [rooms, setRooms] = useState<Room[]>([])
  const [qr, setQr] = useState<{ token: string; booking: Booking } | null>(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  async function load() { const [a,b] = await Promise.all([api<{ bookings: Booking[] }>(orgPath(org.id, '/bookings/my')), api<{ rooms: Room[] }>(orgPath(org.id, '/rooms/list'))]); setBookings(a.bookings); setRooms(b.rooms) }
  useEffect(() => { load().catch((e) => setError(e.message)) }, [org.id])
  async function act(work: () => Promise<unknown>, message: string) { setBusy(true); setError(''); setNotice(''); try { await work(); await load(); setNotice(message) } catch (e) { setError((e as Error).message) } finally { setBusy(false) } }
  async function pay(booking: Booking, outcome: 'success' | 'fail') { await act(() => api(orgPath(org.id, `/bookings/${booking.id}/pay`), 'POST', { outcome }, crypto.randomUUID()), outcome === 'success' ? 'Бронь оплачена. QR-пропуск можно получить ниже.' : 'Моковая оплата отклонена. Слот снова доступен.') }
  async function issue(booking: Booking) { setError(''); try { const { qrPayload } = await api<{ qrPayload: string }>(orgPath(org.id, `/bookings/${booking.id}/qr`), 'POST'); setQr({ token: qrPayload, booking }) } catch (e) { setError((e as Error).message) } }
  return <><SectionTitle eyebrow="ВАШИ ВСТРЕЧИ" title="Мои бронирования" subtitle="Оплачивайте слоты, управляйте встречами и открывайте QR-пропуск." action={<Link className="button button-primary" to={`/app/${org.id}/book`}><Plus size={17} /> Новая бронь</Link>} /><ErrorMessage message={error} />{notice && <div className="success-alert"><Check size={17} />{notice}</div>}{bookings.length ? <div className="booking-cards">{bookings.map((booking) => <div className="booking-card" key={booking.id}><div className="booking-card-icon"><DoorOpen size={26} /></div><div className="booking-card-main"><div className="booking-card-top"><span className={`state ${booking.status === 'active' ? 'active' : booking.status === 'pending_payment' ? 'pending' : 'failed'}`}>{booking.status === 'active' ? 'Оплачено' : booking.status === 'pending_payment' ? 'Ожидает оплаты' : booking.status === 'cancelled' ? 'Отменено' : 'Время оплаты истекло'}</span><small>№ {booking.id.slice(0, 8)}</small></div><h2>Переговорная · {rooms.find((r) => r.id === booking.roomId)?.name || 'Ваше пространство'}</h2><p><CalendarDays size={17} /> {booking.startsAt ? `Встреча ${dateTime(booking.startsAt)} — ${new Date(booking.endsAt || booking.startsAt).toISOString().slice(11, 16)} UTC` : `Бронь создана ${dateTime(booking.createdAt)}`}</p>{booking.status === 'pending_payment' && <p className="booking-deadline"><Clock3 size={16} /> Оплатить до {booking.paymentExpiresAt ? dateTime(booking.paymentExpiresAt) : 'окончания удержания'}</p>}<div className="booking-actions">{booking.status === 'pending_payment' && <><button className="button button-primary" disabled={busy} onClick={() => pay(booking, 'success')}><CreditCard size={17} /> Оплатить тестово</button><button className="button button-outline" disabled={busy} onClick={() => pay(booking, 'fail')}>Отклонить оплату</button></>}{booking.status === 'active' && <button className="button button-primary" disabled={busy} onClick={() => issue(booking)}><QrCode size={17} /> Показать QR</button>}{(booking.status === 'active' || booking.status === 'pending_payment') && <button className="text-button danger" disabled={busy} onClick={() => act(() => api(orgPath(org.id, `/bookings/${booking.id}/cancel`), 'POST'), 'Бронь отменена.')}>Отменить бронь</button>}</div></div></div>)}</div> : <Empty icon={<CalendarDays />} title="Встреч пока нет" text="Найдите свободное время и создайте первую бронь." action={<Link className="button button-primary" to={`/app/${org.id}/book`}>Найти комнату</Link>} />}{qr && <div className="modal-backdrop" onClick={() => setQr(null)}><div className="qr-modal" role="dialog" aria-modal="true" aria-label="QR-пропуск" onClick={(e) => e.stopPropagation()}><button className="modal-close icon-button" onClick={() => setQr(null)}><X size={20} /></button><span className="eyebrow">ВАШ ЦИФРОВОЙ ПРОПУСК</span><h2>Покажите код на входе</h2><div className="qr-frame"><QRCodeSVG value={qr.token} size={210} level="M" /></div><p>Пропуск действует с 10 минут до начала встречи до окончания слота. Повторный выпуск заменит этот код.</p><small>Бронь № {qr.booking.id.slice(0, 8)}</small></div></div>}</>
}

function CalendarPanel({ org }: { org: Coworking }) {
  const [date, setDate] = useState(todayUTC())
  const [slots, setSlots] = useState<CalendarSlot[]>([])
  const [error, setError] = useState('')
  useEffect(() => {
    setError('')
    api<{ slots: CalendarSlot[] }>(orgPath(org.id, `/calendar?date=${date}`))
      .then((r) => setSlots(r.slots || []))
      .catch((e) => setError(e.message))
  }, [org.id, date])
  const groups = Array.from(new Map(slots.map((slot) => [slot.roomId, slot.roomName])).entries())
  return <div className="panel occupancy-panel"><div className="panel-heading"><div><span className="eyebrow">ПО КОМНАТАМ</span><h2>Календарь занятости</h2></div><label className="calendar-input">Дата <input type="date" value={date} onChange={(e) => setDate(e.target.value)} /></label></div><ErrorMessage message={error} /><div className="calendar-legend"><span><i className="free" /> Свободно</span><span><i className="held" /> Ожидает оплаты</span><span><i className="booked" /> Забронировано</span></div>{groups.length ? <div className="occupancy-grid">{groups.map(([roomId, roomName]) => <div className="occupancy-room" key={roomId}><h3><DoorOpen size={17} /> {roomName}</h3>{slots.filter((slot) => slot.roomId === roomId).map((slot) => <div className={`occupancy-slot ${slot.status}`} key={slot.id}><span>{new Date(slot.startsAt).toISOString().slice(11, 16)}–{new Date(slot.endsAt).toISOString().slice(11, 16)}</span><strong>{slot.status === 'free' ? 'Свободно' : slot.status === 'held' ? 'Ожидает оплаты' : 'Занято'}</strong></div>)}</div>)}</div> : <Empty icon={<CalendarDays />} title="На эту дату нет слотов" text="Добавьте расписание комнате или выберите другую дату." />}</div>
}

function AdminBookings({ org }: WorkspaceProps) {
  const [bookings, setBookings] = useState<Booking[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [error, setError] = useState('')
  useEffect(() => { api<{ bookings: Booking[]; pagination: { total: number } }>(orgPath(org.id, `/bookings/list?page=${page}&pageSize=20`)).then((r) => { setBookings(r.bookings); setTotal(r.pagination.total) }).catch((e) => setError(e.message)) }, [org.id, page])
  return <><SectionTitle eyebrow="КАЛЕНДАРЬ ЗАНЯТОСТИ" title="Бронирования" subtitle="Все встречи вашего коворкинга и их текущие статусы." action={<span className="count-badge">Всего {total}</span>} /><ErrorMessage message={error} /><CalendarPanel org={org} /><div className="panel table-panel">{bookings.length ? <><div className="table-wrap"><table><thead><tr><th>Бронь</th><th>Слот</th><th>Участник</th><th>Создана</th><th>Статус</th></tr></thead><tbody>{bookings.map((booking) => <tr key={booking.id}><td><strong>#{booking.id.slice(0, 8)}</strong></td><td>{booking.startsAt ? dateTime(booking.startsAt) : booking.slotId.slice(0, 8) + "…"}</td><td>{booking.userId.slice(0, 8)}…</td><td>{dateTime(booking.createdAt)}</td><td><span className={`state ${booking.status === 'active' ? 'active' : booking.status === 'pending_payment' ? 'pending' : 'failed'}`}>{booking.status === 'active' ? 'Оплачено' : booking.status === 'pending_payment' ? 'Ожидает оплаты' : booking.status === 'cancelled' ? 'Отменено' : 'Истекло'}</span></td></tr>)}</tbody></table></div><div className="pagination"><button className="button button-outline" disabled={page === 1} onClick={() => setPage((p) => p - 1)}>Назад</button><span>Страница {page}</span><button className="button button-outline" disabled={page * 20 >= total} onClick={() => setPage((p) => p + 1)}>Вперёд</button></div></> : <Empty icon={<CalendarDays />} title="Бронирований пока нет" text="Когда участники забронируют комнаты, встречи появятся здесь." />}</div></>
}

function CheckinPage({ org }: WorkspaceProps) {
  const [payload, setPayload] = useState('')
  const [simulateArrival, setSimulateArrival] = useState(true)
  const [result, setResult] = useState<{ allowed: boolean; bookingId: string; roomId: string; simulated: boolean } | null>(null)
  const [error, setError] = useState('')
  const [scanning, setScanning] = useState(false)
  const videoRef = useRef<HTMLVideoElement>(null)
  const controlsRef = useRef<{ stop: () => void } | null>(null)
  useEffect(() => () => controlsRef.current?.stop(), [])
  async function verify(value = payload) {
    setError(''); setResult(null)
    try { const data = await api<{ allowed: boolean; bookingId: string; roomId: string; simulated: boolean }>(orgPath(org.id, '/access/verify'), 'POST', { qrPayload: value.trim(), simulateArrival }); setResult(data) }
    catch (e) { setError((e as Error).message) }
  }
  async function startCamera() {
    setError('')
    try { setScanning(true); await new Promise((resolve) => setTimeout(resolve, 50)); if (!videoRef.current) return; const { BrowserQRCodeReader } = await import('@zxing/browser'); const reader = new BrowserQRCodeReader(); controlsRef.current = await reader.decodeFromVideoDevice(undefined, videoRef.current, (decoded) => { if (decoded) { const text = decoded.getText(); setPayload(text); controlsRef.current?.stop(); setScanning(false); verify(text) } }) }
    catch (e) { setScanning(false); setError((e as Error).message || 'Камера недоступна') }
  }
  function stopCamera() { controlsRef.current?.stop(); controlsRef.current = null; setScanning(false) }
  return <><SectionTitle eyebrow="КОНТРОЛЬ ДОСТУПА" title="Проверка QR" subtitle="Считайте код камерой или вставьте его содержимое вручную." /><div className="checkin-layout"><div className="panel scanner-panel"><div className="scanner-area">{scanning ? <video ref={videoRef} className="scanner-video" muted playsInline /> : <><ScanLine size={62} strokeWidth={1.2} /><strong>Камера для считывания QR</strong><p>Разрешите доступ к камере в браузере.</p></>}</div><button className={`button button-full ${scanning ? 'button-outline' : 'button-primary'}`} onClick={scanning ? stopCamera : startCamera}>{scanning ? 'Остановить камеру' : 'Включить камеру'}</button></div><div className="panel form-panel"><span className="eyebrow">РУЧНАЯ ПРОВЕРКА</span><h2>Проверить пропуск</h2><p>Код действителен только в назначенное время и при наличии прав на комнату.</p><label className="demo-check"><input type="checkbox" checked={simulateArrival} onChange={(e) => setSimulateArrival(e.target.checked)} /> Имитировать время встречи для демонстрации</label><label>Содержимое QR-кода<textarea value={payload} onChange={(e) => setPayload(e.target.value)} placeholder="Вставьте строку из QR-кода" rows={4} /></label><button className="button button-dark" disabled={!payload.trim()} onClick={() => verify()}><ShieldCheck size={17} /> Проверить доступ</button><ErrorMessage message={error} />{result && <div className="access-success"><BadgeCheck size={29} /><div><strong>Доступ разрешён{result.simulated ? ' (демо)' : ''}</strong><span>Бронь #{result.bookingId.slice(0, 8)} · Комната #{result.roomId.slice(0, 8)}</span></div></div>}</div></div></>
}

export default function App() {
  const navigate = useNavigate()
  const [token, setCurrentToken] = useState(getToken())
  function onAuth(value: string) { setToken(value); setCurrentToken(value) }
  function logout() { setToken(null); setCurrentToken(null); navigate('/') }
  return <Routes><Route path="/" element={<Landing />} /><Route path="/login" element={<AuthPage mode="login" onAuth={onAuth} />} /><Route path="/register" element={<AuthPage mode="register" onAuth={onAuth} />} /><Route path="/join/:token" element={<JoinPage onLogin={() => navigate('/login')} />} /><Route path="/app" element={token ? <WorkspaceChooser onLogout={logout} /> : <Navigate to="/login" replace />} /><Route path="/app/:orgId/:section" element={token ? <WorkspaceShell onLogout={logout} /> : <Navigate to="/login" replace />} /><Route path="*" element={<Navigate to="/" replace />} /></Routes>
}
