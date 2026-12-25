<template>
  <span class="logo">
    <svg viewBox="0 0 64 64" width="30" height="30" aria-hidden="true">
      <rect width="64" height="64" rx="14" fill="#de6c20" />
      <g fill="#fff">
        <rect x="14" y="30" width="6" height="20" rx="3" />
        <rect x="25" y="18" width="6" height="32" rx="3" />
        <rect x="36" y="24" width="6" height="26" rx="3" />
        <rect x="47" y="12" width="6" height="38" rx="3" />
      </g>
    </svg>
    <span class="name">open<b>.fm</b></span>
  </span>
</template>

<style scoped>
.logo {
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.name {
  font-size: 21px;
  font-weight: 600;
  letter-spacing: -0.3px;
  color: var(--text);
}

.name b {
  color: var(--primary);
  font-weight: 700;
}
</style>
