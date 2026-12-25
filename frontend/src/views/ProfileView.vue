<template>
  <div class="page">
    <h1 class="title">Профиль</h1>

    <div class="grid">
      <section class="card">
        <div class="section-title"><h2>Данные</h2></div>
        <form @submit.prevent="saveProfile">
          <div class="field">
            <label>Email</label>
            <input :value="auth.user?.email" type="email" disabled />
          </div>
          <div class="field">
            <label>Имя пользователя</label>
            <input v-model.trim="name" type="text" required />
            <span class="hint">Это username для скробблеров (last.fm, Audioscrobbler 1.2)</span>
          </div>
          <div class="field">
            <label>Часовой пояс</label>
            <select v-model="timezone">
              <option v-for="zone in zones" :key="zone" :value="zone">{{ zone }}</option>
            </select>
            <span class="hint">По нему считаются дни и недели в статистике</span>
          </div>
          <div v-if="profileMessage" class="alert" :class="profileMessage.ok ? 'alert-ok' : 'alert-error'">
            {{ profileMessage.text }}
          </div>
          <button class="btn btn-primary" :disabled="busy">Сохранить</button>
        </form>
      </section>

      <section class="card">
        <div class="section-title"><h2>Пароль</h2></div>
        <form @submit.prevent="savePassword">
          <div class="field">
            <label>Текущий пароль</label>
            <input v-model="currentPassword" type="password" autocomplete="current-password" required />
          </div>
          <div class="field">
            <label>Новый пароль</label>
            <input v-model="newPassword" type="password" autocomplete="new-password" minlength="6" required />
          </div>
          <div v-if="passwordMessage" class="alert" :class="passwordMessage.ok ? 'alert-ok' : 'alert-error'">
            {{ passwordMessage.text }}
          </div>
          <button class="btn btn-primary" :disabled="busy">Изменить пароль</button>
        </form>
      </section>
    </div>

    <section class="card block">
      <div class="section-title"><h2>API-токены</h2></div>
      <p class="muted small">
        Токен — это ключ сессии (<code>sk</code>) last.fm и user token ListenBrainz. Он показывается один раз;
        отозванный токен перестаёт работать сразу.
      </p>

      <form class="new-token" @submit.prevent="createToken">
        <input v-model.trim="tokenName" type="text" placeholder="Название, например «yaradio»" maxlength="64" />
        <button class="btn btn-primary" :disabled="busy">Выпустить токен</button>
      </form>

      <div v-if="created" class="created">
        <div class="created-head">
          Новый токен <b>{{ created.record.name }}</b> — скопируйте его сейчас, потом он не будет показан:
        </div>
        <div class="token-line">
          <code class="token">{{ created.token }}</code>
          <button class="btn btn-outline btn-small" @click="copy(created.token)">
            <Icon name="copy" :size="15" /> {{ copied ? 'Скопировано' : 'Копировать' }}
          </button>
        </div>
      </div>

      <div v-if="!tokens" class="spinner" />
      <div v-else-if="!tokens.length" class="empty">Токенов пока нет</div>
      <table v-else class="tokens">
        <thead><tr><th>Название</th><th>Токен</th><th>Создан</th><th>Использован</th><th /></tr></thead>
        <tbody>
          <tr v-for="token in tokens" :key="token.id" :class="{ revoked: token.revoked_at }">
            <td>
              {{ token.name }}
              <span v-if="token.revoked_at" class="revoked-badge">отозван</span>
            </td>
            <td><code>{{ token.hint }}</code></td>
            <td class="small muted">{{ dateTime(token.created_at, tz) }}</td>
            <td class="small muted">{{ token.last_used_at ? timeAgo(token.last_used_at, tz) : 'никогда' }}</td>
            <td class="actions">
              <button v-if="!token.revoked_at" class="btn btn-danger btn-small" @click="revoke(token)">Отозвать</button>
              <button v-else class="btn btn-ghost btn-small" title="Убрать из списка" @click="remove(token)">
                <Icon name="trash" :size="15" />
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </section>

    <section v-if="info" class="card block">
      <div class="section-title"><h2>Подключение скробблеров</h2></div>
      <div class="connect">
        <div>
          <h3>Last.fm API 2.0</h3>
          <p class="small muted">Для клиентов, где можно указать свой адрес last.fm (Pano Scrobbler, Web Scrobbler, свои скрипты).</p>
          <dl>
            <dt>URL</dt><dd><code>{{ info.endpoints.lastfm }}</code></dd>
            <dt>Логин</dt><dd><code>{{ auth.user?.name }}</code> или email</dd>
            <dt>Пароль</dt><dd>API-токен (или пароль аккаунта — тогда токен выпустится сам)</dd>
            <dt>api_key / secret</dt><dd>любые, подпись не проверяется</dd>
            <dt>Авторизация</dt><dd><code>{{ info.endpoints.auth }}</code></dd>
          </dl>
        </div>
        <div>
          <h3>ListenBrainz</h3>
          <p class="small muted">Navidrome, Jellyfin, Multi-Scrobbler, Pano Scrobbler.</p>
          <dl>
            <dt>API URL</dt><dd><code>{{ info.endpoints.listenbrainz }}</code></dd>
            <dt>User token</dt><dd>API-токен</dd>
          </dl>
          <h3 class="sub">Audioscrobbler 1.2</h3>
          <p class="small muted">mpdscribble, старые плееры.</p>
          <dl>
            <dt>URL</dt><dd><code>{{ info.endpoints.audioscrobbler }}</code></dd>
            <dt>Пароль</dt><dd>API-токен</dd>
          </dl>
        </div>
      </div>

      <h3 class="sub">yaradio</h3>
      <p class="small muted">В <code>backend/lib/lastfm.py</code> поменяйте адрес, а в конфиге укажите токен вместо пароля:</p>
      <pre class="snippet">self.lastfm_url = "{{ info.endpoints.lastfm }}?format=json"

# config/config.yaml
lastfm:
  user: "{{ auth.user?.name }}"
  password: "&lt;API-токен&gt;"</pre>
    </section>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import Icon from '../components/Icon.vue'
import { api, auth, loadInfo } from '../api'
import { dateTime, timeAgo } from '../format'

const info = ref(null)
const busy = ref(false)

const name = ref(auth.user?.name || '')
const timezone = ref(auth.user?.timezone || 'UTC')
const profileMessage = ref(null)

const currentPassword = ref('')
const newPassword = ref('')
const passwordMessage = ref(null)

const tokens = ref(null)
const tokenName = ref('')
const created = ref(null)
const copied = ref(false)

const tz = computed(() => auth.user?.timezone)

const zones = computed(() => {
  let list = []
  try {
    list = Intl.supportedValuesOf('timeZone')
  } catch {
    list = ['UTC', 'Europe/Moscow', 'Europe/Samara']
  }
  if (!list.includes('UTC')) list = ['UTC', ...list]
  if (!list.includes(timezone.value)) list = [timezone.value, ...list]
  return list
})

async function loadTokens() {
  tokens.value = await api.get('/user/tokens')
}

onMounted(() => {
  loadInfo().then((r) => (info.value = r)).catch(() => {})
  loadTokens()
})

async function guard(action, message) {
  busy.value = true
  message.value = null
  try {
    await action()
  } catch (e) {
    message.value = { ok: false, text: e.message }
  } finally {
    busy.value = false
  }
}

const saveProfile = () =>
  guard(async () => {
    auth.user = await api.patch('/user/me', { name: name.value, timezone: timezone.value })
    profileMessage.value = { ok: true, text: 'Сохранено' }
  }, profileMessage)

const savePassword = () =>
  guard(async () => {
    await api.post('/user/me/password', { current_password: currentPassword.value, new_password: newPassword.value })
    currentPassword.value = ''
    newPassword.value = ''
    passwordMessage.value = { ok: true, text: 'Пароль изменён' }
  }, passwordMessage)

async function createToken() {
  busy.value = true
  try {
    created.value = await api.post('/user/tokens', { name: tokenName.value })
    copied.value = false
    tokenName.value = ''
    await loadTokens()
  } finally {
    busy.value = false
  }
}

async function copy(text) {
  try {
    await navigator.clipboard.writeText(text)
    copied.value = true
  } catch {
    copied.value = false
  }
}

async function revoke(token) {
  if (!confirm(`Отозвать токен «${token.name}»? Скробблеры с ним перестанут работать.`)) return
  await api.post(`/user/tokens/${token.id}/revoke`)
  if (created.value?.record.id === token.id) created.value = null
  await loadTokens()
}

async function remove(token) {
  await api.delete(`/user/tokens/${token.id}`)
  await loadTokens()
}
</script>

<style scoped>
.title {
  margin-bottom: 20px;
}

.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  align-items: start;
}

.block {
  margin-top: 20px;
}

.new-token {
  display: flex;
  gap: 10px;
  margin: 14px 0;
  max-width: 560px;
}

.created {
  margin-bottom: 16px;
  padding: 14px 16px;
  border-radius: 10px;
  background: var(--primary-faint);
  border: 1px solid var(--primary-soft);
}

.created-head {
  font-size: 14px;
  margin-bottom: 8px;
}

.token-line {
  display: flex;
  gap: 10px;
  align-items: center;
  flex-wrap: wrap;
}

.token {
  font-size: 15px;
  padding: 6px 10px;
  background: #fff;
  user-select: all;
  word-break: break-all;
}

.tokens {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}

.tokens th {
  text-align: left;
  font-size: 12px;
  font-weight: 500;
  color: var(--muted);
  padding: 6px 8px;
  border-bottom: 1px solid var(--line);
}

.tokens td {
  padding: 10px 8px;
  border-bottom: 1px solid #f1f1f1;
}

.tokens tr.revoked td {
  color: var(--muted);
}

.revoked-badge {
  margin-left: 6px;
  padding: 1px 8px;
  border-radius: 10px;
  background: #eee;
  font-size: 11px;
}

.actions {
  text-align: right;
}

.connect {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 28px;
}

.connect h3,
.sub {
  margin-bottom: 4px;
}

.sub {
  margin-top: 18px;
}

dl {
  display: grid;
  grid-template-columns: 120px 1fr;
  gap: 6px 12px;
  margin: 10px 0 0;
  font-size: 14px;
}

dt {
  color: var(--muted);
}

dd {
  margin: 0;
  word-break: break-all;
}

.snippet {
  margin: 8px 0 0;
  padding: 14px 16px;
  border-radius: 8px;
  background: #2b2621;
  color: #f6e7da;
  font-size: 13px;
  overflow-x: auto;
}

@media (max-width: 900px) {
  .grid,
  .connect {
    grid-template-columns: 1fr;
  }

  .tokens {
    display: block;
    overflow-x: auto;
  }

  .new-token {
    flex-direction: column;
  }
}
</style>
