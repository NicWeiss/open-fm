import { reactive } from 'vue'

const SESSION_KEY = 'openfm.session'

function readSession() {
  try {
    return localStorage.getItem(SESSION_KEY) || ''
  } catch {
    return ''
  }
}

export const auth = reactive({
  session: readSession(),
  user: null,
  info: null,
})

export function setSession(session) {
  auth.session = session || ''
  try {
    if (session) localStorage.setItem(SESSION_KEY, session)
    else localStorage.removeItem(SESSION_KEY)
  } catch {
    // private mode: the session lives until the page is closed
  }
  if (!session) auth.user = null
}

export class ApiError extends Error {
  constructor(status, detail) {
    super(detail)
    this.status = status
  }
}

let onUnauthorized = () => {}
export function setUnauthorizedHandler(handler) {
  onUnauthorized = handler
}

export async function request(method, path, body, { form = false } = {}) {
  const headers = {}
  if (auth.session) headers.Session = auth.session

  let payload
  if (form) {
    payload = body
  } else if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(body)
  }

  let response
  try {
    response = await fetch('/api/v1' + path, { method, headers, body: payload })
  } catch {
    throw new ApiError(0, 'Сервер недоступен')
  }

  const data = await response.json().catch(() => ({}))
  if (!response.ok) {
    if (response.status === 401) {
      setSession('')
      onUnauthorized()
    }
    throw new ApiError(response.status, translate(data.detail) || `Ошибка ${response.status}`)
  }

  return data
}

export const api = {
  get: (path) => request('GET', path),
  post: (path, body = {}) => request('POST', path, body),
  patch: (path, body = {}) => request('PATCH', path, body),
  delete: (path) => request('DELETE', path),
  upload: (path, formData) => request('POST', path, formData, { form: true }),
}

export async function loadUser() {
  if (!auth.session) return null
  auth.user = await api.get('/user/me')
  return auth.user
}

export async function loadInfo() {
  if (!auth.info) auth.info = await api.get('/info')
  return auth.info
}

const messages = {
  'Wrong email or password': 'Неверный email или пароль',
  'Email is busy': 'Этот email уже зарегистрирован',
  'Name is busy': 'Это имя уже занято',
  'Code already sent': 'Код уже отправлен, проверьте почту (повторно можно через 3 минуты)',
  'Error while sending code': 'Не удалось отправить письмо',
  'Code wrong or expired': 'Код неверный или устарел',
  'Restore code is wrong': 'Ссылка восстановления неверна или устарела',
  'User with this email not found': 'Пользователь с таким email не найден',
  'Registration is closed': 'Регистрация закрыта',
  'Wrong email': 'Неверный email',
  'Password is too short': 'Пароль слишком короткий (минимум 6 символов)',
  'Current password is wrong': 'Текущий пароль неверен',
  'Unknown timezone': 'Неизвестный часовой пояс',
  'Another import is in progress': 'Уже идёт другой импорт',
  'last.fm API key is required': 'Нужен API-ключ last.fm',
  'Auth required': 'Нужно войти',
  'File is too big': 'Файл слишком большой',
}

function translate(detail) {
  if (!detail) return detail
  if (detail.startsWith('Name must be')) return 'Имя: 2–30 символов, латиница, цифры, «_», «.» или «-»'
  return messages[detail] || detail
}
