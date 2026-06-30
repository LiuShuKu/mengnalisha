<script setup>
import { ref } from 'vue'
import { darkTheme } from 'naive-ui'
import {
  ConstructOutline, SettingsOutline, InformationCircleOutline,
  TimeOutline, MoonOutline, SunnyOutline,
} from '@vicons/ionicons5'
import Workbench from './components/Workbench.vue'
import Settings from './components/Settings.vue'
import History from './components/History.vue'
import About from './components/About.vue'
import logo from './assets/mengnalisha.png'

const view = ref('workbench')
const isDark = ref(false)
const historyRef = ref(null)

const nav = [
  { key: 'workbench', label: '工作台', icon: ConstructOutline },
  { key: 'history', label: '历史', icon: TimeOutline },
  { key: 'settings', label: '设置', icon: SettingsOutline },
  { key: 'about', label: '关于', icon: InformationCircleOutline },
]

function go(key) {
  view.value = key
  if (key === 'history' && historyRef.value) historyRef.value.reload()
}

// 暖珊瑚／蜜桃主题（取自 萌娜丽莎 logo），大圆角
const themeOverrides = {
  common: {
    primaryColor: '#EC8A73',
    primaryColorHover: '#F19C87',
    primaryColorPressed: '#D97559',
    primaryColorSuppl: '#F19C87',
    borderRadius: '14px',
    fontWeightStrong: '600',
  },
}
</script>

<template>
  <n-config-provider :theme="isDark ? darkTheme : null" :theme-overrides="themeOverrides">
    <n-message-provider>
      <n-dialog-provider>
        <div class="shell" :class="{ dark: isDark }">
          <aside class="side">
            <div class="brand">
              <img :src="logo" class="brand-logo" alt="萌娜丽莎" />
              <div class="brand-txt">
                <strong>萌娜丽莎</strong>
                <span>原型对齐工作台</span>
              </div>
            </div>

            <nav class="nav">
              <button
                v-for="n in nav" :key="n.key"
                class="nav-item" :class="{ on: view === n.key }"
                @click="go(n.key)">
                <n-icon :component="n.icon" size="18" />
                <span>{{ n.label }}</span>
              </button>
            </nav>

            <div class="side-foot">
              <button class="theme-btn" @click="isDark = !isDark">
                <n-icon :component="isDark ? SunnyOutline : MoonOutline" size="16" />
                <span>{{ isDark ? '浅色外观' : '深色外观' }}</span>
              </button>
              <p class="ver">v2.0 · 输入·参考·输出 · 本地</p>
            </div>
          </aside>

          <main class="main">
            <Workbench v-show="view === 'workbench'" />
            <History v-show="view === 'history'" ref="historyRef" />
            <Settings v-show="view === 'settings'" @go-workbench="go('workbench')" />
            <About v-show="view === 'about'" />
          </main>
        </div>
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<style scoped>
.shell { display: flex; height: 100vh; width: 100vw; }

/* 侧栏：浅色暖调（默认） */
.side {
  width: 216px; flex: 0 0 216px; height: 100%;
  background: linear-gradient(185deg, #FFF1EA 0%, #FFE7DC 100%);
  display: flex; flex-direction: column; padding: 22px 15px;
  border-right: 1px solid #F4DBCF;
}
.brand { display: flex; align-items: center; gap: 11px; padding: 4px 6px 26px; }
.brand-logo {
  width: 40px; height: 40px; border-radius: 50%; object-fit: cover;
  box-shadow: 0 4px 16px rgba(236,138,115,.4); border: 2px solid #fff;
}
.brand-txt { display: flex; flex-direction: column; line-height: 1.25; }
.brand-txt strong { color: #5a4038; font-size: 15px; letter-spacing: .5px; }
.brand-txt span { color: #b3978c; font-size: 10.5px; letter-spacing: .3px; }

.nav { display: flex; flex-direction: column; gap: 5px; flex: 1; }
.nav-item {
  display: flex; align-items: center; gap: 11px;
  border: 0; background: transparent; color: #9a7d70;
  padding: 11px 14px; border-radius: 14px; cursor: pointer;
  font-size: 14px; text-align: left; transition: .15s;
}
.nav-item:hover { background: rgba(236,138,115,.13); color: #c4674e; }
.nav-item.on {
  background: linear-gradient(135deg, #F2997F, #F4B59B);
  color: #fff; box-shadow: 0 6px 20px rgba(236,138,115,.42);
}

.side-foot { border-top: 1px solid #F4DBCF; padding-top: 14px; }
.theme-btn {
  display: flex; align-items: center; gap: 8px; width: 100%;
  border: 1px solid #F0D2C5; background: rgba(255,255,255,.5); color: #9a7d70;
  padding: 9px 12px; border-radius: 12px; cursor: pointer; font-size: 12.5px; transition: .15s;
}
.theme-btn:hover { background: #fff; color: #c4674e; }
.ver { color: #bba79d; font-size: 10.5px; margin-top: 12px; text-align: center; }

.main { flex: 1; height: 100%; overflow: hidden; position: relative; }

/* 深色外观下的侧栏（暖调） */
.shell.dark .side {
  background: linear-gradient(185deg, #271d19 0%, #1c1411 100%);
  border-right: 1px solid rgba(255,255,255,.06);
}
.shell.dark .brand-txt strong { color: #fff; }
.shell.dark .brand-txt span { color: #9a8278; }
.shell.dark .nav-item { color: #c3ab9f; }
.shell.dark .nav-item:hover { background: rgba(236,138,115,.16); color: #fff; }
.shell.dark .side-foot { border-top-color: rgba(255,255,255,.08); }
.shell.dark .theme-btn { border-color: rgba(255,255,255,.14); background: transparent; color: #d7c6bc; }
.shell.dark .theme-btn:hover { background: rgba(255,255,255,.06); color: #fff; }
.shell.dark .ver { color: #7d6c63; }
</style>
