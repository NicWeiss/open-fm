<template>
  <div class="page">
    <h1 class="title">Импорт истории</h1>

    <div class="grid">
      <section class="card">
        <div class="section-title"><h2>С last.fm через API</h2></div>
        <p class="muted small">
          История читается методом <code>user.getRecentTracks</code> по 200 треков на страницу в фоне —
          можно закрыть страницу. Повторные прослушивания не дублируются.
        </p>

        <form @submit.prevent="startLastfm">
          <div class="field">
            <label>Пользователь last.fm</label>
            <input v-model.trim="lastfmUser" type="text" required />
          </div>
          <div class="field">
            <label>API key {{ info?.has_lastfm_api_key ? '(необязательно)' : '' }}</label>
            <input v-model.trim="apiKey" type="text" :required="!info?.has_lastfm_api_key" />
            <span class="hint">
              <template v-if="info?.has_lastfm_api_key">По умолчанию используется ключ сервера. </template>
              Ключ можно получить на <a href="https://www.last.fm/api/account/create" target="_blank" rel="noopener">last.fm/api</a>.
            </span>
          </div>
          <label class="check"><input v-model="onlyNew" type="checkbox" /> Только новее последнего прослушивания здесь</label>

          <details class="advanced">
            <summary>Другой сервис</summary>
            <div class="field">
              <label>URL API, совместимого с last.fm</label>
              <input v-model.trim="apiUrl" type="text" placeholder="https://ws.audioscrobbler.com/2.0/" />
              <span class="hint">Например, libre.fm или другой open-fm (ключом тогда будет его токен).</span>
            </div>
          </details>

          <div v-if="lastfmError" class="alert alert-error">{{ lastfmError }}</div>
          <button class="btn btn-primary" :disabled="busy || hasActive">Начать импорт</button>
        </form>
      </section>

      <section class="card">
        <div class="section-title"><h2>Из файла</h2></div>
        <p class="muted small">Если API недоступен — загрузите выгрузку истории:</p>
        <ul class="formats small">
          <li><b>CSV</b> из <a href="https://benjaminbenben.com/lastfm-to-csv/" target="_blank" rel="noopener">lastfm-to-csv</a>:
            <code>artist,album,track,date</code></li>
          <li><b>CSV / JSON</b> из <a href="https://lastfm.ghan.nl/export/" target="_blank" rel="noopener">lastfm.ghan.nl/export</a></li>
          <li>любой CSV с заголовком <code>artist, track, album, uts|date</code></li>
        </ul>
        <p class="muted small">Время в файле считается в UTC.</p>

        <label class="drop" :class="{ over: dragOver }" @dragover.prevent="dragOver = true" @dragleave="dragOver = false"
          @drop.prevent="onDrop">
          <Icon name="upload" :size="26" />
          <span>{{ file ? file.name : 'Перетащите файл сюда или нажмите для выбора' }}</span>
          <input type="file" accept=".csv,.json,.tsv,.txt" @change="choose($event.target.files[0])" />
        </label>

        <div class="target">
          <span class="small muted">Что в файле:</span>
          <div class="tabs">
            <button type="button" :class="{ active: target === 'scrobbles' }" @click="target = 'scrobbles'">Прослушивания</button>
            <button type="button" :class="{ active: target === 'loved' }" @click="target = 'loved'">Любимые треки</button>
          </div>
        </div>
        <p v-if="target === 'loved'" class="small muted">
          Лайки восстановятся с исходными датами (колонка времени — момент, когда трек отмечен).
        </p>

        <div v-if="fileError" class="alert alert-error">{{ fileError }}</div>
        <button class="btn btn-primary" :disabled="!file || busy || hasActive" @click="upload">Загрузить</button>
      </section>
    </div>

    <section v-if="covers" class="card block">
      <div class="section-title">
        <h2>Обложки альбомов</h2>
        <span class="muted small">ищутся в фоне: Cover Art Archive → iTunes → MusicBrainz</span>
      </div>
      <div class="progress big"><div :style="{ width: pct(covers.with_cover, covers.albums) + '%' }" /></div>
      <p class="small covers-line">
        С обложкой <b>{{ number(covers.with_cover) }}</b> из {{ number(covers.albums) }} альбомов
        ({{ pct(covers.with_cover, covers.albums) }}%) · проверено {{ number(covers.checked) }}
        <span v-if="covers.checked < covers.albums" class="muted"> · осталось {{ number(covers.albums - covers.checked) }}</span>
      </p>
      <div class="sources small muted">
        <span v-for="(count, name) in covers.by_source" :key="name">{{ sourceNames[name] || name }}: {{ number(count) }}</span>
      </div>
    </section>

    <section class="card block">
      <div class="section-title"><h2>Импорты</h2></div>
      <div v-if="!jobs" class="spinner" />
      <div v-else-if="!jobs.length" class="empty">Импортов ещё не было</div>
      <table v-else class="jobs">
        <thead>
          <tr><th>Источник</th><th>Статус</th><th>Прогресс</th><th>Добавлено</th><th>Пропущено</th><th>Начат</th><th /></tr>
        </thead>
        <tbody>
          <tr v-for="job in jobs" :key="job.id">
            <td>
              <template v-if="job.kind === 'lastfm'">
                last.fm: <b>{{ job.lastfm_user }}</b>
                <div v-if="job.api_url" class="muted small ellipsis">{{ job.api_url }}</div>
                <div v-if="job.from_ts" class="muted small">только новые</div>
              </template>
              <template v-else>
                {{ job.target === 'loved' ? 'любимые' : 'файл' }}: <b>{{ job.file_name }}</b>
              </template>
            </td>
            <td>
              <span class="status" :class="job.status">{{ statuses[job.status] }}</span>
              <div v-if="job.error" class="err small">{{ job.error }}</div>
            </td>
            <td class="progress-cell">
              <div class="progress"><div :style="{ width: progress(job) + '%' }" /></div>
              <span class="small muted">{{ progressText(job) }}</span>
            </td>
            <td>{{ number(job.imported) }}</td>
            <td>{{ number(job.skipped) }}</td>
            <td class="small muted">{{ dateTime(job.created_at, auth.user?.timezone) }}</td>
            <td>
              <button v-if="active(job)" class="btn btn-danger btn-small" @click="cancel(job)">Отменить</button>
            </td>
          </tr>
        </tbody>
      </table>
    </section>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import Icon from '../components/Icon.vue'
import { api, auth, loadInfo } from '../api'
import { dateTime, number } from '../format'

const info = ref(null)
const jobs = ref(null)
const covers = ref(null)

const sourceNames = { coverartarchive: 'Cover Art Archive', itunes: 'iTunes', musicbrainz: 'MusicBrainz', scrobbler: 'от скробблеров' }
const pct = (part, all) => (all ? Math.round((part / all) * 1000) / 10 : 0)
const loadCovers = () => api.get('/stats/covers').then((r) => (covers.value = r)).catch(() => {})

const lastfmUser = ref('')
const apiKey = ref('')
const apiUrl = ref('')
const onlyNew = ref(false)
const lastfmError = ref('')

const file = ref(null)
const target = ref('scrobbles')
const dragOver = ref(false)

// lastfm.ghan.nl names the files lovedtracks-<user>-<time>.csv
function choose(chosen) {
  file.value = chosen || null
  if (chosen) target.value = /loved/i.test(chosen.name) ? 'loved' : 'scrobbles'
}
const fileError = ref('')
const busy = ref(false)

const statuses = { pending: 'в очереди', running: 'идёт', done: 'готово', failed: 'ошибка', canceled: 'отменён' }
const active = (job) => job.status === 'pending' || job.status === 'running'
const hasActive = computed(() => jobs.value?.some(active))

function progress(job) {
  if (job.status === 'done') return 100
  if (job.kind === 'lastfm') return job.total_pages ? Math.round((job.page / job.total_pages) * 100) : 0
  return job.total ? Math.round(((job.imported + job.skipped) / job.total) * 100) : 0
}

function progressText(job) {
  if (job.kind === 'lastfm') {
    return job.total_pages ? `стр. ${job.page} из ${job.total_pages} · ${number(job.total)} всего` : '—'
  }
  return `${number(job.imported + job.skipped)} из ${number(job.total)}`
}

async function loadJobs() {
  jobs.value = await api.get('/imports')
}

let timer
onMounted(async () => {
  info.value = await loadInfo().catch(() => null)
  loadCovers()
  await loadJobs()
  let ticks = 0
  timer = setInterval(() => {
    if (hasActive.value) loadJobs().catch(() => {})
    if (++ticks % 15 === 0) loadCovers()
  }, 2000)
})
onUnmounted(() => clearInterval(timer))

async function startLastfm() {
  busy.value = true
  lastfmError.value = ''
  try {
    await api.post('/imports/lastfm', {
      lastfm_user: lastfmUser.value,
      api_key: apiKey.value,
      api_url: apiUrl.value,
      only_new: onlyNew.value,
    })
    await loadJobs()
  } catch (e) {
    lastfmError.value = e.message
  } finally {
    busy.value = false
  }
}

function onDrop(event) {
  dragOver.value = false
  choose(event.dataTransfer.files[0])
}

async function upload() {
  busy.value = true
  fileError.value = ''
  try {
    const form = new FormData()
    form.append('file', file.value)
    form.append('target', target.value)
    await api.upload('/imports/file', form)
    file.value = null
    await loadJobs()
  } catch (e) {
    fileError.value = e.message
  } finally {
    busy.value = false
  }
}

async function cancel(job) {
  await api.post(`/imports/${job.id}/cancel`)
  await loadJobs()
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

.hint a,
.formats a {
  color: var(--primary);
}

.check {
  margin-bottom: 14px;
}

.advanced {
  margin-bottom: 16px;
  font-size: 14px;
}

.advanced summary {
  cursor: pointer;
  color: var(--text-soft);
  margin-bottom: 10px;
}

.formats {
  padding-left: 18px;
  margin: 0 0 8px;
  color: var(--text-soft);
}

.formats li {
  margin-bottom: 4px;
}

.target {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}

.drop {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 26px 16px;
  margin-bottom: 14px;
  border: 2px dashed #e0d6cd;
  border-radius: 10px;
  color: var(--muted);
  text-align: center;
  font-size: 14px;
  cursor: pointer;
}

.drop.over,
.drop:hover {
  border-color: var(--primary);
  color: var(--primary);
  background: var(--primary-faint);
}

.drop input {
  position: absolute;
  inset: 0;
  opacity: 0;
  cursor: pointer;
}

.jobs {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}

.jobs th {
  text-align: left;
  font-size: 12px;
  font-weight: 500;
  color: var(--muted);
  padding: 6px 8px;
  border-bottom: 1px solid var(--line);
}

.jobs td {
  padding: 10px 8px;
  border-bottom: 1px solid #f1f1f1;
  vertical-align: top;
}

.status {
  display: inline-block;
  padding: 1px 10px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
  background: #eee;
}

.status.running,
.status.pending {
  background: var(--primary-faint);
  color: var(--primary);
}

.status.done {
  background: #eaf6ed;
  color: #22693a;
}

.status.failed {
  background: #fdecec;
  color: #a51616;
}

.err {
  margin-top: 4px;
  color: #a51616;
  max-width: 260px;
}

.progress-cell {
  min-width: 160px;
}

.progress {
  height: 6px;
  border-radius: 3px;
  background: #f0ede9;
  overflow: hidden;
  margin: 7px 0 4px;
}

.progress.big {
  height: 10px;
  border-radius: 5px;
}

.covers-line {
  margin: 4px 0 6px;
}

.sources {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
}

.progress div {
  height: 100%;
  background: var(--primary);
  transition: width 0.4s;
}

@media (max-width: 900px) {
  .grid {
    grid-template-columns: 1fr;
  }

  .jobs {
    display: block;
    overflow-x: auto;
  }
}
</style>
