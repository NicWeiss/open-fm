<template>
  <AuthLayout>
    <h2 class="title">Новый пароль</h2>
    <div v-if="error" class="alert alert-error">{{ error }}</div>

    <div v-if="done" class="alert alert-ok">Пароль изменён, теперь можно войти.</div>
    <form v-else-if="valid" @submit.prevent="save">
      <div class="field">
        <label>Новый пароль</label>
        <input v-model="password" type="password" autocomplete="new-password" minlength="6" required />
      </div>
      <div class="field">
        <label>Повторите пароль</label>
        <input v-model="repeat" type="password" autocomplete="new-password" minlength="6" required />
      </div>
      <button class="btn btn-primary btn-full" :disabled="busy">Сохранить</button>
    </form>
    <div v-else-if="checking" class="spinner" />

    <p class="links"><RouterLink :to="{ name: 'login' }">Ко входу</RouterLink></p>
  </AuthLayout>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import AuthLayout from './AuthLayout.vue'
import { api } from '../api'

const route = useRoute()
const code = String(route.params.code)

const checking = ref(true)
const valid = ref(false)
const done = ref(false)
const busy = ref(false)
const error = ref('')
const password = ref('')
const repeat = ref('')

onMounted(async () => {
  try {
    await api.post('/auth/restore/verify-restore-code', { code })
    valid.value = true
  } catch (e) {
    error.value = e.message
  } finally {
    checking.value = false
  }
})

async function save() {
  error.value = ''
  if (password.value !== repeat.value) {
    error.value = 'Пароли не совпадают'
    return
  }

  busy.value = true
  try {
    await api.post('/auth/restore/restore-password', { code, password: password.value })
    done.value = true
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.title {
  margin-bottom: 18px;
  text-align: center;
}

.links {
  margin: 16px 0 0;
  text-align: center;
  font-size: 13px;
}

.links a {
  color: var(--primary);
}
</style>
