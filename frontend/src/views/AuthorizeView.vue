<template>
  <div class="page narrow">
    <div class="card">
      <h1>Доступ для приложения</h1>

      <div v-if="loading" class="spinner" />
      <div v-else-if="error" class="alert alert-error">{{ error }}</div>
      <div v-else-if="done" class="alert alert-ok">
        Доступ разрешён. Вернитесь в приложение — оно получит токен само.
      </div>

      <template v-else>
        <p>
          Приложение <code>{{ apiKey || 'без api_key' }}</code> просит разрешение скробблить от имени
          <b>{{ auth.user?.name }}</b> и читать вашу статистику.
        </p>
        <p class="muted small">Для приложения будет выпущен отдельный API-токен — его можно отозвать в профиле.</p>
        <div class="buttons">
          <button class="btn btn-primary" :disabled="busy" @click="approve">Разрешить</button>
          <RouterLink to="/" class="btn btn-ghost">Отказать</RouterLink>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api, auth } from '../api'

// last.fm: /api/auth/?api_key=..&token=..  (desktop) or ?api_key=..&cb=..  (web)
const route = useRoute()
const apiKey = String(route.query.api_key || '')
const token = String(route.query.token || '')
const callback = String(route.query.cb || '')

const loading = ref(true)
const busy = ref(false)
const done = ref(false)
const error = ref('')

onMounted(async () => {
  try {
    if (token) {
      const request = await api.get(`/lastfm-auth/${encodeURIComponent(token)}`)
      if (request.approved) done.value = true
    } else if (!callback) {
      error.value = 'В ссылке нет token или cb'
    }
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
})

async function approve() {
  busy.value = true
  error.value = ''
  try {
    if (token) {
      await api.post(`/lastfm-auth/${encodeURIComponent(token)}/approve`)
      done.value = true
    } else {
      const { redirect } = await api.post('/lastfm-auth-web', { api_key: apiKey, cb: callback })
      window.location.href = redirect
    }
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.narrow {
  max-width: 560px;
}

h1 {
  margin-bottom: 16px;
}

.buttons {
  display: flex;
  gap: 10px;
  margin-top: 18px;
}
</style>
