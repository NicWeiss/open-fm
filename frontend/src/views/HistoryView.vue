<template>
  <div class="page">
    <div class="head">
      <h1>История прослушиваний</h1>
      <div class="filters">
        <label>с <input v-model="from" type="date" @change="apply" /></label>
        <label>по <input v-model="to" type="date" @change="apply" /></label>
        <button v-if="from || to" class="btn btn-ghost btn-small" @click="reset">Сбросить</button>
      </div>
    </div>

    <div class="card">
      <p v-if="data" class="muted small total">{{ playsLabel(data.total) }}</p>
      <div v-if="loading && !data" class="spinner" />
      <div v-else-if="error" class="alert alert-error">{{ error }}</div>
      <template v-else-if="data">
        <TrackList :items="data.items" grouped removable :class="{ dim: loading }" @changed="load" />
        <Pagination :page="data.page" :total-pages="data.total_pages" @change="goPage" />
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import TrackList from '../components/TrackList.vue'
import Pagination from '../components/Pagination.vue'
import { api } from '../api'
import { playsLabel } from '../format'

const route = useRoute()
const router = useRouter()

const data = ref(null)
const loading = ref(false)
const error = ref('')
const from = ref(route.query.from || '')
const to = ref(route.query.to || '')

async function load() {
  loading.value = true
  error.value = ''
  const params = new URLSearchParams({ page: route.query.page || 1, per_page: 50 })
  if (route.query.from) params.set('from', route.query.from)
  if (route.query.to) params.set('to', route.query.to)

  try {
    data.value = await api.get('/stats/history?' + params)
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

watch(() => route.query, load, { immediate: true })

function goPage(page) {
  router.push({ query: { ...route.query, page } })
  window.scrollTo({ top: 0 })
}

function apply() {
  const query = {}
  if (from.value) query.from = from.value
  if (to.value) query.to = to.value
  router.push({ query })
}

function reset() {
  from.value = ''
  to.value = ''
  apply()
}
</script>

<style scoped>
.head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;
  margin-bottom: 20px;
}

.filters {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  font-size: 13px;
  color: var(--muted);
}

.filters input {
  height: 34px;
  padding: 0 8px;
  border: 1px solid #d9d9d9;
  border-radius: 8px;
  font: inherit;
  color: var(--text);
}

.total {
  margin: 0 0 8px;
}

.dim {
  opacity: 0.5;
}
</style>
