import { createApp } from 'vue'
import '@fontsource/poppins/400.css'
import '@fontsource/poppins/500.css'
import '@fontsource/poppins/600.css'
import '@fontsource/poppins/700.css'
import './styles/main.css'

import App from './App.vue'
import router from './router'
import { setUnauthorizedHandler } from './api'

setUnauthorizedHandler(() => {
  const current = router.currentRoute.value
  if (!current.meta.public) router.push({ name: 'login', query: { next: current.fullPath } })
})

createApp(App).use(router).mount('#app')
