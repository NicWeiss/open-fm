<template>
  <header class="header">
    <div class="inner">
      <RouterLink to="/" class="brand"><Logo /></RouterLink>

      <button class="burger" aria-label="Меню" @click="open = !open"><Icon name="menu" :size="22" /></button>

      <nav :class="{ open }" @click="open = false">
        <RouterLink to="/" exact-active-class="active">Обзор</RouterLink>
        <RouterLink to="/history" active-class="active">История</RouterLink>
        <RouterLink to="/top/tracks" active-class="active" :class="{ active: route.name === 'top' }">Топ</RouterLink>
        <RouterLink to="/report" active-class="active">Неделя</RouterLink>
        <RouterLink to="/year" active-class="active">Год</RouterLink>
        <RouterLink to="/import" active-class="active">Импорт</RouterLink>
        <span class="spacer" />
        <RouterLink to="/profile" class="user" active-class="active">
          <span class="avatar">{{ initial }}</span>
          <span>{{ auth.user?.name }}</span>
        </RouterLink>
        <button class="logout" title="Выйти" @click="logout"><Icon name="logout" /></button>
      </nav>
    </div>
  </header>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Logo from './Logo.vue'
import Icon from './Icon.vue'
import { api, auth, setSession } from '../api'

const route = useRoute()
const router = useRouter()
const open = ref(false)

const initial = computed(() => (auth.user?.name || '?').slice(0, 1).toUpperCase())

async function logout() {
  try {
    await api.post('/auth/logout')
  } finally {
    setSession('')
    router.push({ name: 'login' })
  }
}
</script>

<style scoped>
.header {
  position: sticky;
  top: 0;
  z-index: 20;
  background: rgba(255, 255, 255, 0.94);
  backdrop-filter: blur(8px);
  border-bottom: 1px solid var(--line);
}

.inner {
  max-width: 1180px;
  margin: 0 auto;
  padding: 0 20px;
  height: 62px;
  display: flex;
  align-items: center;
  gap: 28px;
}

nav {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 4px;
}

nav a {
  padding: 8px 12px;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 500;
  color: var(--text-soft);
}

nav a:hover {
  color: var(--primary);
}

nav a.active {
  color: var(--primary);
  background: var(--primary-faint);
}

.spacer {
  flex: 1;
}

.user {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.avatar {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  display: inline-grid;
  place-items: center;
  background: var(--band);
  color: #fff;
  font-weight: 600;
  font-size: 13px;
}

.logout,
.burger {
  border: 0;
  background: transparent;
  color: var(--muted);
  cursor: pointer;
  padding: 8px;
  border-radius: 8px;
}

.logout:hover,
.burger:hover {
  color: var(--primary);
}

.burger {
  display: none;
  margin-left: auto;
}

@media (max-width: 900px) {
  .burger {
    display: block;
  }

  nav {
    display: none;
    position: absolute;
    top: 62px;
    left: 0;
    right: 0;
    flex-direction: column;
    align-items: stretch;
    padding: 10px 16px 16px;
    background: #fff;
    border-bottom: 1px solid var(--line);
    box-shadow: 0 12px 24px rgba(0, 0, 0, 0.06);
  }

  nav.open {
    display: flex;
  }

  .spacer {
    display: none;
  }

  .logout {
    align-self: flex-start;
  }
}
</style>
