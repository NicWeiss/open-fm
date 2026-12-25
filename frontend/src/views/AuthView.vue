<template>
  <AuthLayout>
    <div class="tabs switch">
      <RouterLink :to="{ name: 'login', query: route.query }" :class="{ active: mode === 'login' }">Вход</RouterLink>
      <RouterLink v-if="!info?.sign_up_disabled" :to="{ name: 'signup', query: route.query }" :class="{ active: mode === 'signup' }">
        Регистрация
      </RouterLink>
    </div>

    <div v-if="error" class="alert alert-error">{{ error }}</div>
    <div v-if="notice" class="alert alert-ok">{{ notice }}</div>

    <!-- login -->
    <form v-if="mode === 'login'" @submit.prevent="login">
      <div class="field">
        <label>Email или имя</label>
        <input v-model.trim="email" type="text" autocomplete="username" required />
      </div>
      <div class="field">
        <label>Пароль</label>
        <input v-model="password" type="password" autocomplete="current-password" required />
      </div>
      <button class="btn btn-primary btn-full" :disabled="busy">Войти</button>
      <p class="links"><RouterLink :to="{ name: 'restore' }">Забыли пароль?</RouterLink></p>
    </form>

    <!-- sign up: email -> code from the letter -> profile -->
    <form v-else-if="mode === 'signup'" @submit.prevent="codeSent ? signUp() : sendCode()">
      <div class="field">
        <label>Email</label>
        <input v-model.trim="email" type="email" autocomplete="email" :disabled="codeSent" required />
      </div>

      <template v-if="codeSent">
        <div class="field">
          <label>Код из письма</label>
          <input v-model.trim="code" type="text" inputmode="numeric" maxlength="4" autocomplete="one-time-code" required />
          <span class="hint">Код действует 3 минуты. <a href="#" @click.prevent="resetCode">Изменить email</a></span>
        </div>
        <div class="field">
          <label>Имя пользователя</label>
          <input v-model.trim="name" type="text" autocomplete="nickname" required />
          <span class="hint">Используется как username в скробблерах: латиница, цифры, «_ . -»</span>
        </div>
        <div class="field">
          <label>Пароль</label>
          <input v-model="password" type="password" autocomplete="new-password" minlength="6" required />
        </div>
      </template>

      <button class="btn btn-primary btn-full" :disabled="busy">
        {{ codeSent ? 'Зарегистрироваться' : 'Получить код' }}
      </button>
    </form>

    <!-- password restore -->
    <form v-else @submit.prevent="restore">
      <p class="muted small">Укажите email — пришлём ссылку для смены пароля.</p>
      <div class="field">
        <label>Email</label>
        <input v-model.trim="email" type="email" autocomplete="email" required />
      </div>
      <button class="btn btn-primary btn-full" :disabled="busy">Отправить ссылку</button>
      <p class="links"><RouterLink :to="{ name: 'login' }">Вернуться ко входу</RouterLink></p>
    </form>
  </AuthLayout>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AuthLayout from './AuthLayout.vue'
import { api, auth, loadInfo, loadUser, setSession } from '../api'

const route = useRoute()
const router = useRouter()

const mode = computed(() => route.name)
const info = ref(null)

const email = ref('')
const password = ref('')
const code = ref('')
const name = ref('')
const codeSent = ref(false)

const busy = ref(false)
const error = ref('')
const notice = ref('')

onMounted(async () => {
  info.value = await loadInfo().catch(() => null)
})

const client = () => ({ name: 'web', os: navigator.platform || '' })

async function run(action) {
  busy.value = true
  error.value = ''
  notice.value = ''
  try {
    await action()
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}

async function enter(session) {
  setSession(session)
  auth.user = null
  await loadUser()
  const next = typeof route.query.next === 'string' && route.query.next.startsWith('/') ? route.query.next : '/'
  router.replace(next)
}

const login = () =>
  run(async () => {
    const { session } = await api.post('/auth/login', { email: email.value, password: password.value, client: client() })
    await enter(session)
  })

const sendCode = () =>
  run(async () => {
    await api.post('/auth/get_code', { email: email.value })
    codeSent.value = true
    notice.value = 'Код отправлен на почту'
  })

function resetCode() {
  codeSent.value = false
  code.value = ''
  notice.value = ''
}

const signUp = () =>
  run(async () => {
    const { session } = await api.post('/auth/sign_up', {
      email: email.value,
      code: code.value,
      name: name.value,
      password: password.value,
      timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
      client: client(),
    })
    await enter(session)
  })

const restore = () =>
  run(async () => {
    await api.post('/auth/restore', { email: email.value })
    notice.value = 'Ссылка для смены пароля отправлена на почту'
  })
</script>

<style scoped>
.switch {
  display: flex;
  margin-bottom: 20px;
}

.switch a {
  flex: 1;
  text-align: center;
}

.links {
  margin: 16px 0 0;
  text-align: center;
  font-size: 13px;
}

.links a,
.hint a {
  color: var(--primary);
}
</style>
