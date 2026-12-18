<template>
  <div class="login-layout">
    <div class="login-backdrop" aria-hidden="true">
      <svg class="kg-network" viewBox="0 0 1440 900" preserveAspectRatio="xMidYMid slice" focusable="false">
        <g class="kg-drift">
          <g class="kg-edges">
            <line x1="180" y1="220" x2="330" y2="140" />
            <line x1="330" y1="140" x2="420" y2="300" />
            <line x1="420" y1="300" x2="260" y2="420" />
            <line x1="260" y1="420" x2="180" y2="220" />
            <line x1="420" y1="300" x2="560" y2="180" />
            <line x1="560" y1="180" x2="640" y2="360" />
            <line x1="640" y1="360" x2="520" y2="520" />
            <line x1="520" y1="520" x2="420" y2="300" />
            <line x1="560" y1="180" x2="760" y2="240" />
            <line x1="760" y1="240" x2="640" y2="360" />
            <line x1="760" y1="240" x2="880" y2="420" />
            <line x1="880" y1="420" x2="700" y2="560" />
            <line x1="700" y1="560" x2="640" y2="360" />
            <line x1="760" y1="240" x2="980" y2="180" />
            <line x1="980" y1="180" x2="1120" y2="320" />
            <line x1="1120" y1="320" x2="880" y2="420" />
            <line x1="1120" y1="320" x2="1240" y2="460" />
            <line x1="1240" y1="460" x2="1040" y2="540" />
            <line x1="1040" y1="540" x2="880" y2="420" />
            <line x1="980" y1="180" x2="1300" y2="200" />
            <line x1="1300" y1="200" x2="1120" y2="320" />
            <line x1="1040" y1="540" x2="860" y2="660" />
            <line x1="860" y1="660" x2="700" y2="560" />
            <line x1="520" y1="520" x2="380" y2="640" />
            <line x1="380" y1="640" x2="260" y2="420" />
            <line x1="1040" y1="540" x2="1160" y2="680" />
            <line x1="1160" y1="680" x2="1240" y2="460" />
          </g>
          <g class="kg-signals" aria-hidden="true">
            <path pathLength="100" d="m180 220 150-80 90 160 140-120 200 60 220-60 320 20" />
            <path pathLength="100" d="m260 420 160-120 100 220 120-160 60 200 180-140 160 120 200-80" />
          </g>
          <g class="kg-nodes">
            <circle cx="180" cy="220" r="4" />
            <circle cx="330" cy="140" r="3.5" />
            <circle class="kg-hub kg-pulse" cx="420" cy="300" r="6" />
            <circle cx="260" cy="420" r="4" />
            <circle cx="560" cy="180" r="3.5" />
            <circle class="kg-pulse" cx="640" cy="360" r="4.5" />
            <circle cx="520" cy="520" r="4" />
            <circle class="kg-hub kg-pulse" cx="760" cy="240" r="6" />
            <circle cx="880" cy="420" r="4" />
            <circle class="kg-hub kg-pulse" cx="700" cy="560" r="5.5" />
            <circle cx="980" cy="180" r="3.5" />
            <circle class="kg-hub kg-pulse" cx="1120" cy="320" r="6" />
            <circle cx="1040" cy="540" r="4" />
            <circle cx="1240" cy="460" r="4" />
            <circle cx="1300" cy="200" r="3.5" />
            <circle cx="860" cy="660" r="3.5" />
            <circle cx="380" cy="640" r="3.5" />
            <circle cx="1160" cy="680" r="3.5" />
            <circle class="kg-ring" cx="420" cy="300" r="12" />
            <circle class="kg-ring" cx="760" cy="240" r="12" />
            <circle class="kg-ring" cx="1120" cy="320" r="12" />
            <circle class="kg-ring" cx="700" cy="560" r="11" />
          </g>
        </g>
      </svg>
    </div>
    <header class="login-header">
      <a href="/" class="header-logo"><ProductBrand /></a>
      <div class="language-switch" @keydown.esc.stop="showLanguageMenu = false">
        <button type="button" class="language-trigger" :aria-expanded="showLanguageMenu"
          :title="currentLangOption?.label" @click="toggleLanguageMenu">
          <t-icon name="internet" size="16px" />
          {{ currentLangOption?.shortLabel }}
          <t-icon name="chevron-down" size="14px" />
        </button>
        <div v-if="showLanguageMenu" class="language-dropdown">
          <button v-for="lang in languageOptions" :key="lang.value" type="button"
            class="language-option" :aria-pressed="currentLanguage === lang.value" @click="selectLanguage(lang.value)">
            {{ lang.label }}
            <t-icon v-if="currentLanguage === lang.value" name="check" />
          </button>
        </div>
      </div>
    </header>

    <main class="login-main">
      <section class="showcase-section" aria-labelledby="showcase-title">
        <div class="showcase-intro">
          <h1 id="showcase-title">{{ $t('platform.subtitle') }}</h1>
          <p>{{ $t('platform.description') }}</p>
          <div class="feature-tags">
            <span>{{ $t('platform.rag') }}</span>
            <span>{{ $t('platform.agent') }}</span>
            <span>{{ $t('platform.wiki') }}</span>
            <span>{{ $t('platform.hybridSearch') }}</span>
          </div>
        </div>
        <div class="carousel">
          <swiper :modules="modules" :slides-per-view="1" :loop="true"
            :autoplay="{ delay: 3600, disableOnInteraction: false, pauseOnMouseEnter: true }"
            effect="fade" :fade-effect="{ crossFade: true }" :speed="450"
            :pagination="{ clickable: true }"
            :a11y="{ nextSlideMessage: copy.next, prevSlideMessage: copy.previous, paginationBulletMessage: copy.slide }"
            @swiper="setCarousel">
            <swiper-slide v-for="(slide, slideIndex) in slides" :key="slide.key">
              <article class="diagram">
                <header class="diagram-header">
                  <t-icon class="diagram-symbol" :name="['file-search', 'layers', 'share', 'root-list'][slideIndex]" size="18px" aria-hidden="true" />
                  <h2>{{ slide.title }}</h2>
                  <p>{{ slide.description }}</p>
                </header>
                <div class="diagram-canvas">
                  <div class="diagram-steps">
                    <div v-for="(step, index) in slide.steps" :key="step.title"
                      class="diagram-step" :class="'diagram-step--' + index">
                      <h3>{{ step.title }}</h3>
                      <ul><li v-for="item in step.items" :key="item">{{ item }}</li></ul>
                      <p>{{ step.note }}</p>
                    </div>
                  </div>
                  <div class="diagram-connectors" aria-hidden="true">
                    <span></span><span></span><span></span>
                  </div>
                  <div class="diagram-outcome">{{ slide.outcome }}</div>
                </div>
              </article>
            </swiper-slide>
          </swiper>
          <button type="button" class="carousel-control" :aria-label="playing ? copy.pause : copy.play"
            :title="playing ? copy.pause : copy.play" @click="toggleAutoplay">
            <t-icon :name="playing ? 'pause' : 'play'" size="15px" />
          </button>
        </div>
      </section>

      <section class="form-card" aria-labelledby="form-title">
        <div v-if="inviteLookup" class="invite-banner">
          <t-icon name="link" size="18px" />
          <div>
            <strong>{{ $t('inviteRegister.bannerTitle', { tenant: inviteLookup.tenant_name || '' }) }}</strong>
            <p>{{ $t(isRegisterMode ? 'inviteRegister.bannerHint' : 'inviteRegister.bannerHintLogin') }}</p>
          </div>
        </div>
        <p v-else-if="inviteLookupError" class="invite-banner invite-banner--error" role="alert">
          {{ inviteLookupError }}
        </p>
        <header class="form-header">
          <span class="form-symbol" aria-hidden="true"><t-icon :name="isRegisterMode ? 'user-add' : 'lock-on'" size="23px" /></span>
          <h2 id="form-title">{{ $t(isRegisterMode ? 'auth.createAccount' : 'auth.login') }}</h2>
          <p>{{ $t(isRegisterMode ? 'auth.registerSubtitle' : 'auth.subtitle') }}</p>
        </header>

        <t-form v-if="!isRegisterMode" ref="formRef" :data="formData" :rules="formRules"
          layout="vertical" label-align="top" @submit="handleLogin">
          <t-form-item :label="$t('auth.username')" name="username">
            <t-input v-model="formData.username" :placeholder="$t('auth.usernamePlaceholder')" size="large"
              autocomplete="username" :disabled="loading" @enter="handleLogin">
              <template #prefix-icon><t-icon name="user" /></template>
            </t-input>
          </t-form-item>
          <t-form-item :label="$t('auth.password')" name="password">
            <t-input v-model="formData.password" :placeholder="$t('auth.passwordPlaceholder')" type="password"
              autocomplete="current-password" size="large" :disabled="loading" @enter="handleLogin">
              <template #prefix-icon><t-icon name="lock-on" /></template>
            </t-input>
          </t-form-item>
          <LoginCaptcha ref="captchaRef" v-model="formData.captchaCode" :disabled="loading"
            @change="captchaId = $event" @submit="handleLogin" />
          <t-button type="submit" theme="primary" size="large" block :loading="loading"
            :disabled="!captchaId" class="submit-button">
            {{ $t(loading ? 'auth.loggingIn' : 'auth.login') }}
          </t-button>
          <t-button v-if="oidcEnabled" type="button" theme="default" variant="outline" size="large" block
            class="oidc-button" :loading="oidcLoading" :disabled="loading" @click="handleOIDCLogin">
            {{ oidcLoading ? $t('auth.redirectingToOIDC') : oidcLoginText }}
          </t-button>
          <template v-if="registrationEnabled">
            <div class="form-divider"><span>{{ $t('auth.firstTime') }}</span></div>
            <t-button type="button" theme="primary" variant="outline" size="large" block
              class="create-button" :disabled="loading" @click="toggleMode">
              {{ $t('auth.createAccount') }}
            </t-button>
          </template>
        </t-form>

        <template v-else-if="registrationEnabled">
          <t-form ref="registerFormRef" :data="registerData" :rules="registerRules" layout="vertical"
            label-align="top" @submit="handleRegister">
            <t-form-item :label="$t('auth.username')" name="username">
              <t-input v-model="registerData.username" :placeholder="$t('auth.usernamePlaceholder')"
                size="large" autocomplete="username" :disabled="loading" />
            </t-form-item>
            <t-form-item :label="$t('auth.password')" name="password">
              <t-input v-model="registerData.password" :placeholder="$t('auth.passwordPlaceholder')" type="password"
                autocomplete="new-password" size="large" :disabled="loading" />
            </t-form-item>
            <t-form-item :label="$t('auth.confirmPassword')" name="confirmPassword">
              <t-input v-model="registerData.confirmPassword" :placeholder="$t('auth.confirmPasswordPlaceholder')"
                type="password" autocomplete="new-password" size="large" :disabled="loading" @enter="handleRegister" />
            </t-form-item>
            <t-button type="submit" theme="primary" size="large" block :loading="loading" class="submit-button">
              {{ $t(loading ? 'auth.registering' : 'auth.register') }}
            </t-button>
          </t-form>
          <div class="form-footer">
            <span>{{ $t('auth.haveAccount') }}</span>
            <button type="button" class="link-button" :disabled="loading" @click="toggleMode">{{ $t('auth.backToLogin') }}</button>
          </div>
        </template>

      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, nextTick, onMounted, onBeforeUnmount, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import ProductBrand from '@/components/ProductBrand.vue'
import LoginCaptcha from './LoginCaptcha.vue'
import { useRoleLabel } from '@/composables/useRoleLabel'
import { notifyLoginSuccess } from '@/utils/loginNotify'
import { canRegister } from './registrationPolicy'
import { newPasswordRules } from '@/utils/passwordPolicy'
import { Swiper, SwiperSlide } from 'swiper/vue'
import type { Swiper as SwiperInstance } from 'swiper'
import { A11y, Autoplay, EffectFade, Pagination } from 'swiper/modules'
import 'swiper/css'
import 'swiper/css/effect-fade'
import 'swiper/css/pagination'
import {
  login,
  register,
  getOIDCAuthorizationURL,
  getOIDCConfig,
  autoSetup,
  getAuthConfig,
  userInfoFromApi,
  getInvitationByToken,
  registerByInvite,
  type InviteLookup,
} from '@/api/auth'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const { t, tm, locale } = useI18n()
const { formatRole, roleIcon } = useRoleLabel()

const modules = [A11y, Autoplay, EffectFade, Pagination]
const carousel = ref<SwiperInstance>()
const motionPreference = window.matchMedia('(prefers-reduced-motion: reduce)')
const playing = ref(!motionPreference.matches)
function respectMotionPreference() {
  if (motionPreference.matches) {
    playing.value = false
    carousel.value?.autoplay.stop()
  }
}

const copy = computed(() => {
  if (locale.value === 'zh-CN') return {
    pause: '暂停轮播', play: '播放轮播', next: '下一张', previous: '上一张', slide: '转到第 {{index}} 张',
    flows: [
      { steps: [
        { title: '问题理解', items: ['识别问题意图', '提取关键实体', '确定检索范围'], note: '解析用户需求' },
        { title: '检索与推理', items: ['知识检索', '工具调用', '多步推理'], note: '关联相关证据' },
        { title: '生成回答', items: ['整合检索结果', '组织回答内容', '标注来源引用'], note: '保留原文依据' },
      ], outcome: '基于知识与证据生成回答' },
      { steps: [
        { title: '关键词检索', items: ['TF-IDF 权重', '词频统计', '精确匹配'], note: '擅长术语匹配' },
        { title: '向量语义检索', items: ['向量嵌入', '余弦相似度', '近邻搜索'], note: '理解语义关联' },
        { title: '知识图谱', items: ['实体识别', '关系路径', '子图匹配'], note: '探索知识关联' },
      ], outcome: 'RRF 融合排序 · 返回相关结果' },
      { steps: [
        { title: '知识抽取', items: ['解析源文档', '提取主题要点', '识别关键实体'], note: '整理文档内容' },
        { title: '页面生成', items: ['组织知识条目', '生成页面摘要', '记录来源引用'], note: '形成结构化页面' },
        { title: '关联与导航', items: ['建立页面链接', '展示关联图谱', '按目录浏览'], note: '连接相关知识' },
      ], outcome: '构建可浏览的团队知识库' },
      { steps: [
        { title: '文档导入', items: ['PDF / Word', '图片与扫描件', '多格式资料'], note: '统一接入资料' },
        { title: '内容解析', items: ['文字识别', '表格与图片', '版面结构'], note: '保留内容结构' },
        { title: '索引与检索', items: ['切分内容', '建立索引', '定位来源片段'], note: '支持溯源阅读' },
      ], outcome: '从原始文档到可检索知识' },
    ],
  }
  if (locale.value === 'zh-TW') return {
    pause: '暫停輪播', play: '播放輪播', next: '下一張', previous: '上一張', slide: '前往第 {{index}} 張',
    flows: [
      { steps: [
        { title: '問題理解', items: ['識別問題意圖', '擷取關鍵實體', '確定檢索範圍'], note: '解析使用需求' },
        { title: '檢索與推理', items: ['知識檢索', '工具呼叫', '多步推理'], note: '關聯相關證據' },
        { title: '產生回答', items: ['整合檢索結果', '組織回答內容', '標示來源引用'], note: '保留原文依據' },
      ], outcome: '根據知識與證據產生回答' },
      { steps: [
        { title: '關鍵詞檢索', items: ['TF-IDF 權重', '詞頻統計', '精確比對'], note: '擅長術語比對' },
        { title: '向量語意檢索', items: ['向量嵌入', '餘弦相似度', '近鄰搜尋'], note: '理解語意關聯' },
        { title: '知識圖譜', items: ['實體識別', '關係路徑', '子圖比對'], note: '探索知識關聯' },
      ], outcome: 'RRF 融合排序 · 返回相關結果' },
      { steps: [
        { title: '知識擷取', items: ['解析源文件', '擷取主題要點', '識別關鍵實體'], note: '整理文件內容' },
        { title: '頁面生成', items: ['組織知識條目', '產生頁面摘要', '記錄來源引用'], note: '形成結構化頁面' },
        { title: '關聯與導覽', items: ['建立頁面連結', '展示關聯圖譜', '按目錄瀏覽'], note: '連結相關知識' },
      ], outcome: '建立可瀏覽的團隊知識庫' },
      { steps: [
        { title: '文件匯入', items: ['PDF / Word', '圖片與掃描件', '多格式資料'], note: '統一接入資料' },
        { title: '內容解析', items: ['文字識別', '表格與圖片', '版面結構'], note: '保留內容結構' },
        { title: '索引與檢索', items: ['切分內容', '建立索引', '定位來源片段'], note: '支援溯源閱讀' },
      ], outcome: '從原始文件到可檢索知識' },
    ],
  }
  return {
    pause: 'Pause carousel', play: 'Play carousel', next: 'Next slide', previous: 'Previous slide', slide: 'Go to slide {{index}}',
    flows: [
      { steps: [
        { title: 'Understand', items: ['Identify intent', 'Extract entities', 'Define scope'], note: 'Interpret the question' },
        { title: 'Retrieve & reason', items: ['Search knowledge', 'Call tools', 'Reason in steps'], note: 'Find relevant evidence' },
        { title: 'Answer', items: ['Combine findings', 'Compose response', 'Cite sources'], note: 'Preserve provenance' },
      ], outcome: 'Generate an evidence-based answer' },
      { steps: [
        { title: 'Keyword search', items: ['TF-IDF weights', 'Term frequency', 'Exact matching'], note: 'Matches terminology' },
        { title: 'Vector search', items: ['Embeddings', 'Cosine similarity', 'Nearest neighbors'], note: 'Understands semantics' },
        { title: 'Knowledge graph', items: ['Entity recognition', 'Relation paths', 'Subgraph matching'], note: 'Explores connections' },
      ], outcome: 'RRF fusion ranking · Relevant results' },
      { steps: [
        { title: 'Extract', items: ['Parse documents', 'Identify topics', 'Recognize entities'], note: 'Organize sources' },
        { title: 'Create pages', items: ['Structure entries', 'Summarize pages', 'Record references'], note: 'Build readable pages' },
        { title: 'Connect', items: ['Link pages', 'Show graph', 'Browse index'], note: 'Connect concepts' },
      ], outcome: 'Build a navigable knowledge base' },
      { steps: [
        { title: 'Import', items: ['PDF / Word', 'Images and scans', 'Multiple formats'], note: 'Collect documents' },
        { title: 'Parse', items: ['Text recognition', 'Tables and images', 'Page structure'], note: 'Preserve structure' },
        { title: 'Index & search', items: ['Split content', 'Build indexes', 'Locate source'], note: 'Trace evidence' },
      ], outcome: 'Turn source documents into searchable knowledge' },
    ],
  }
})

const slideKeys = ['agenticRag', 'hybridSearch', 'wiki', 'smartDocRetrieval'] as const
const slides = computed(() => slideKeys.map((key, index) => ({
  key,
  title: t(`platform.carousel.${key}Title`),
  description: t(`platform.carousel.${key}Desc`),
  steps: copy.value.flows[index].steps,
  outcome: copy.value.flows[index].outcome,
})))

function setCarousel(instance: SwiperInstance) {
  carousel.value = instance
  if (!playing.value) instance.autoplay.stop()
}

function toggleAutoplay() {
  if (!carousel.value) return
  playing.value = !playing.value
  if (playing.value) carousel.value.autoplay.start()
  else carousel.value.autoplay.stop()
}

// Form references
const formRef = ref()
const captchaRef = ref<InstanceType<typeof LoginCaptcha>>()
const captchaId = ref('')
const registerFormRef = ref()

// State management
const loading = ref(false)
const oidcLoading = ref(false)
const isRegisterMode = ref(false)
const showLanguageMenu = ref(false)
const oidcEnabled = ref(false)
const oidcProviderName = ref('')
// Wait for configuration before showing a registration entry.
const registrationMode = ref('')
const registrationEnabled = computed(() => canRegister(registrationMode.value, !!inviteLookup.value))
const complexPasswordEnabled = ref(false)

// invite-link state. When the URL carries ?token=xxx we resolve it to
// the originating tenant + role and switch the form into a "register
// via invitation" mode when invitation registration is enabled. Submitting the register
// form with this set hits /auth/register-by-invite (auto-login on
// success) instead of /auth/register.
const inviteToken = ref('')
const inviteLookup = ref<InviteLookup | null>(null)
const inviteLookupError = ref('')
const inviteLookupLoading = ref(false)

// Language options
const languageOptions = [
  { value: 'zh-CN', label: '简体中文', shortLabel: '中文', flag: '🇨🇳' },
  { value: 'zh-TW', label: '繁體中文', shortLabel: '繁中', flag: '繁' },
  { value: 'en-US', label: 'English', shortLabel: 'EN', flag: '🇺🇸' },
  { value: 'ru-RU', label: 'Русский', shortLabel: 'RU', flag: '🇷🇺' },
  { value: 'ko-KR', label: '한국어', shortLabel: '한국어', flag: '🇰🇷' },
  { value: 'ja-JP', label: '日本語', shortLabel: '日本語', flag: '🇯🇵' }
]

const currentLanguage = computed(() => locale.value)
const oidcLoginText = computed(() => {
  if (oidcProviderName.value) {
    return t('auth.oidcLoginWithProvider', { provider: oidcProviderName.value })
  }
  return t('auth.oidcLogin')
})
const currentLangOption = computed(() => languageOptions.find(l => l.value === currentLanguage.value))

// Login form data
const formData = reactive<{ [key: string]: any }>({
  username: '',
  password: '',
  captchaCode: '',
})

// Register form data
const registerData = reactive<{ [key: string]: any }>({
  username: '',
  password: '',
  confirmPassword: ''
})

// Login form validation rules
const formRules = computed(() => ({
  username: [
    { required: true, whitespace: true, message: t('auth.usernameRequired'), type: 'error' },
  ],
  password: [
    { required: true, message: t('auth.passwordRequired'), type: 'error' },
  ],
  captchaCode: [
    { required: true, whitespace: true, message: t('auth.captchaRequired'), type: 'error' },
  ],
}))

// Register form validation rules
const registerRules = computed(() => ({
  username: [
    { required: true, message: t('auth.usernameRequired'), type: 'error' },
    { min: 2, message: t('auth.usernameMinLength'), type: 'error' },
    { max: 20, message: t('auth.usernameMaxLength'), type: 'error' },
    {
      pattern: /^[a-zA-Z0-9_\u4e00-\u9fa5]+$/,
      message: t('auth.usernameInvalid'),
      type: 'error'
    }
  ],
  password: newPasswordRules(t, complexPasswordEnabled.value),
  confirmPassword: [
    { required: true, message: t('auth.confirmPasswordRequired'), type: 'error' },
    {
      validator: (val: string) => val === registerData.password,
      message: t('auth.passwordMismatch'),
      type: 'error'
    }
  ]
}))

// Toggle login/register mode
const toggleMode = () => {
  isRegisterMode.value = !isRegisterMode.value && registrationEnabled.value

  Object.keys(registerData).forEach(key => {
    (registerData as any)[key] = ''
  })
}

// Toggle language menu
const toggleLanguageMenu = () => {
  showLanguageMenu.value = !showLanguageMenu.value
}

// Select language
const selectLanguage = (lang: string) => {
  locale.value = lang
  localStorage.setItem('locale', lang)
  showLanguageMenu.value = false
  MessagePlugin.success(t('language.languageSaved'))
}

// Close language menu when clicking outside
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (!target.closest('.language-switch')) {
    showLanguageMenu.value = false
  }
}

// Add click outside listener
onMounted(() => {
  motionPreference.addEventListener('change', respectMotionPreference)
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  motionPreference.removeEventListener('change', respectMotionPreference)
  document.removeEventListener('click', handleClickOutside)
})

const persistLoginResponse = async (response: any, skipRedirect = false) => {
  // Backend renamed `tenant` to `active_tenant` and added `memberships`
  // when tenant-level RBAC landed (issue #1303). The two are otherwise
  // identical — `active_tenant` is the tenant whose ID is encoded in the
  // JWT, defaulting to the user's home tenant on a fresh login.
  const activeTenant = response.active_tenant || response.tenant
  if (response.user && response.token) {
    // user.tenant_id must be the user's HOME tenant (the immutable row
    // on the users table); useHomeTenant() and the home-badge logic both
    // assume so. The ACTIVE tenant (which can differ from home when the
    // server honoured a remembered last-active-tenant preference) is
    // expressed separately via setSelectedTenant below.
    const homeTenantIdRaw = response.user.tenant_id ?? activeTenant?.id ?? ''
    authStore.setUser(userInfoFromApi(response.user, homeTenantIdRaw))
    authStore.setToken(response.token)
    if (response.refresh_token) {
      authStore.setRefreshToken(response.refresh_token)
    }
    if (activeTenant) {
      authStore.setTenant({
        id: String(activeTenant.id) || '',
        name: activeTenant.name || '',
        owner_id: response.user.id || '',
        created_at: activeTenant.created_at || new Date().toISOString(),
        updated_at: activeTenant.updated_at || new Date().toISOString()
      })
    } else {
      authStore.setTenant(null)
    }
    if (Array.isArray(response.memberships)) {
      authStore.setMemberships(response.memberships)
    }
    // If the backend dropped us into a non-home tenant (honoured a
    // remembered "last active tenant" preference), set the override so
    // subsequent requests carry X-Tenant-ID and the UI stays consistent.
    // Otherwise clear any stale override left in localStorage by a
    // previous session for a different account.
    const activeIdNum = Number(activeTenant?.id)
    const homeIdNum = Number(homeTenantIdRaw)
    if (Number.isFinite(activeIdNum) && Number.isFinite(homeIdNum) && activeIdNum !== homeIdNum) {
      authStore.setSelectedTenant(activeIdNum, activeTenant?.name || null)
    } else {
      authStore.setSelectedTenant(null, null)
    }
  }

  // Pull runtime capabilities (including whether ordinary users may create
  // workspaces) before entering the main UI so create actions never flash
  // briefly when the deployment is invitation-only.
  await authStore.refreshFromAuthMe()
  await nextTick()
  if (skipRedirect) return
  router.replace(authStore.hasValidTenant ? '/platform/knowledge-bases' : '/onboarding/workspace')
}

const getBackendOIDCRedirectURI = () => `${window.location.origin}/api/v1/auth/oidc/callback`

const loadOIDCConfig = async () => {
  try {
    const response = await getOIDCConfig()
    oidcEnabled.value = !!response.success && !!response.enabled
    oidcProviderName.value = response.provider_display_name || ''
  } catch {
    oidcEnabled.value = false
    oidcProviderName.value = ''
  }
}

// Registration stays hidden if configuration cannot be loaded.
const loadAuthConfig = async () => {
  try {
    const response = await getAuthConfig()
    registrationMode.value = response.success ? response.registration_mode : ''
    complexPasswordEnabled.value = response.complex_password_enabled
  } catch {
    registrationMode.value = ''
    complexPasswordEnabled.value = false
  }
}

const handleOIDCLogin = async () => {
  try {
    oidcLoading.value = true
    const response = await getOIDCAuthorizationURL(getBackendOIDCRedirectURI())
    const authorizationURL = response.authorization_url

    if (!response.success || !authorizationURL) {
      MessagePlugin.error(response.message || t('auth.oidcLoginFailed'))
      return
    }

    // 跳转 IdP 会丢失 URL 中的 token，暂存到 sessionStorage，回调后由 App.vue 兑换。
    if (inviteToken.value) {
      sessionStorage.setItem('lorepier_pending_invite_token', inviteToken.value)
    }
    window.location.href = authorizationURL
  } catch (error: any) {
    console.error('OIDC 登录跳转失败:', error)
    MessagePlugin.error(error.message || t('auth.oidcLoginFailed'))
  } finally {
    oidcLoading.value = false
  }
}

// 用 token 加入空间并进入应用。会话此时已有效，故即便 token 失效也照常进入（避免困在登录页）。
const acceptAndEnter = async (token: string) => {
  loading.value = true
  try {
    const result = await authStore.acceptInvitationByTokenAndRefresh(token)
    if (result.ok) {
      MessagePlugin.success(t('inviteRegister.joined'))
    } else {
      MessagePlugin.warning(t('inviteRegister.invalidBody'))
    }
  } catch {
    MessagePlugin.warning(t('inviteRegister.invalidBody'))
  } finally {
    loading.value = false
    await nextTick()
    router.replace('/platform/knowledge-bases')
  }
}

// Handle login
const handleLogin = async () => {
  if (loading.value || !captchaId.value) return
  try {
    const valid = await formRef.value?.validate()
    if (valid !== true || loading.value) return

    loading.value = true

    const response = await login({
      username: formData.username.trim(),
      password: formData.password,
      captcha_id: captchaId.value,
      captcha_code: formData.captchaCode.trim(),
    })

    if (response.success) {
      if (inviteToken.value) {
        // 从邀请链接登录：持久化会话后兑换 token 并进入对应空间。
        await persistLoginResponse(response, true)
        await acceptAndEnter(inviteToken.value)
        return
      }
      await persistLoginResponse(response)
      notifyLoginSuccess(response, t, tm, formatRole, roleIcon)
    } else {
      MessagePlugin.error(response.message || t('auth.loginError'))
      await captchaRef.value?.refresh()
    }
  } catch (error: any) {
    console.error('登录错误:', error)
    MessagePlugin.error(error.message || t('auth.loginErrorRetry'))
    await captchaRef.value?.refresh()
  } finally {
    loading.value = false
  }
}

// Handle registration. Dispatches based on whether the user arrived
// with a share-link token: with token -> register-by-invite (auto-
// login on success); without -> the normal self-service register
// (drops back to the login form for the user to sign in).
const handleRegister = async () => {
  if (loading.value || !registrationEnabled.value) return
  try {
    const valid = await registerFormRef.value?.validate()
    if (valid !== true || loading.value) return

    loading.value = true

    if (inviteToken.value) {
      const response = await registerByInvite({
        token: inviteToken.value,
        username: registerData.username.trim(),
        password: registerData.password,
      })
      if (!response.success) {
        MessagePlugin.error(response.message || t('auth.registerFailed'))
        return
      }
      MessagePlugin.success(t('auth.registerSuccess'))
      // register-by-invite returns the same shape as login (token +
      // active_tenant + memberships), so reuse the login persistence
      // path — same store writes, same redirect target.
      await persistLoginResponse(response)
      return
    }

    const response = await register({
      username: registerData.username.trim(),
      password: registerData.password
    })

    if (response.success) {
      MessagePlugin.success(t('auth.registerSuccess'))

      // Switch to login mode and fill in the account
      isRegisterMode.value = false
      formData.username = registerData.username

      // Clear register form
      Object.keys(registerData).forEach(key => {
        (registerData as any)[key] = ''
      })
    } else {
      MessagePlugin.error(response.message || t('auth.registerFailed'))
    }
  } catch (error: any) {
    console.error('注册错误:', error)
    MessagePlugin.error(error.message || t('auth.registerError'))
  } finally {
    loading.value = false
  }
}

// Check if already logged in; for lite edition, attempt transparent auto-setup
onMounted(async () => {
  // Share-link landing: ?token=xxx switches the form into invite-
  // register mode before any other auto-flow (logged-in redirect /
  // auto-setup / OIDC) gets a chance to redirect. Resolution failure
  // surfaces inline; the user can still log in normally if they
  // already have an account. We check this BEFORE the isLoggedIn
  // redirect so an existing session doesn't bounce the user to
  // /platform (and possibly back to /login if the session is stale),
  // dropping the invite token along the way.
  const tokenFromQuery = String(route.query.token || '').trim()
  if (tokenFromQuery) {
    inviteToken.value = tokenFromQuery
    inviteLookupLoading.value = true
    // 1. 先校验 token：无效/过期则停在登录页报错，不进注册模式。
    try {
      const resp = await getInvitationByToken(tokenFromQuery)
      if (resp.success && resp.data) {
        inviteLookup.value = resp.data
      } else {
        inviteLookupError.value = resp.message || t('inviteRegister.invalidBody')
        loadOIDCConfig()
        loadAuthConfig()
        return
      }
    } catch {
      inviteLookupError.value = t('inviteRegister.invalidBody')
      loadOIDCConfig()
      loadAuthConfig()
      return
    } finally {
      inviteLookupLoading.value = false
    }

    // 2. 已登录则直接兑换 token 进入空间（三种模式通用）。
    if (authStore.isLoggedIn && (await authStore.refreshFromAuthMe())) {
      await acceptAndEnter(tokenFromQuery)
      return
    }

    // 3. Only enabled registration modes may create an invited account.
    await loadAuthConfig()
    isRegisterMode.value = registrationEnabled.value
    loadOIDCConfig()
    return
  }

  if (authStore.isLoggedIn) {
    router.replace('/platform/knowledge-bases')
    return
  }

  localStorage.removeItem('lorepier_auto_setup_failed')
  try {
    const response = await autoSetup()
    if (response.success) {
      authStore.setLiteMode(true)
      await persistLoginResponse(response)
      return
    }
  } catch {
    // Auto-setup may be unavailable outside the native Lite shell.
  }

  loadOIDCConfig()
  loadAuthConfig()
})
</script>

<style scoped lang="less">
@login-ink: #10365c;
@login-ink-soft: #51708d;
@login-brand: #1679d1;

.login-layout {
  position: relative;
  display: flex;
  flex-direction: column;
  min-height: 100svh;
  box-sizing: border-box;
  padding: env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left);
  color: @login-ink;
  font-family: Inter, "PingFang SC", "Microsoft YaHei", sans-serif;
}

.login-backdrop {
  position: fixed;
  z-index: 0;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
  background:
    radial-gradient(ellipse at 98% 2%, #8fc8f4 0%, transparent 50%),
    linear-gradient(132deg, #f5fbff 5%, #e1f3ff 42%, #c3e3fb 76%, #8bb9e7);
}

.login-backdrop::before {
  content: "";
  position: absolute;
  inset: 0;
  background:
    repeating-linear-gradient(90deg, rgba(22, 121, 209, .055) 0 1px, transparent 1px 56px),
    repeating-linear-gradient(0deg, rgba(22, 121, 209, .055) 0 1px, transparent 1px 56px);
  mask-image: radial-gradient(ellipse at 50% 40%, #000 0%, transparent 74%);
}

.login-backdrop::after {
  content: "";
  position: absolute;
  inset: -12%;
  background:
    url('@/assets/img/ice-wave.svg') center bottom 2% / 100% auto no-repeat,
    radial-gradient(460px 320px at 78% 20%, rgba(64, 190, 255, .30), transparent 70%),
    radial-gradient(560px 380px at 16% 80%, rgba(23, 121, 209, .20), transparent 70%),
    radial-gradient(340px 240px at 56% 52%, rgba(126, 227, 255, .18), transparent 70%);
  opacity: .74;
  animation: aurora 18s ease-in-out infinite alternate;
}

@keyframes aurora {
  to { transform: translate3d(2.5%, -2%, 0) scale(1.06); }
}

.kg-network {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  opacity: .6;
}

.kg-signals path {
  fill: none;
  stroke: #178de0;
  stroke-width: 2.2;
  stroke-linecap: round;
  stroke-dasharray: 4 96;
  animation: transmit 9s linear infinite;
}
.kg-signals path + path { animation-delay: -4s; }
@keyframes transmit { to { stroke-dashoffset: -100; } }
.kg-drift { animation: kgDrift 32s ease-in-out infinite alternate; }

@keyframes kgDrift { to { transform: translate3d(20px, -14px, 0); } }

.kg-edges line { stroke: #2f8fd6; stroke-opacity: .28; stroke-width: 1.2; }
.kg-edges line:nth-child(odd) { stroke-dasharray: 5 7; stroke-opacity: .2; }

.kg-nodes circle { fill: #1679d1; fill-opacity: .38; }
.kg-nodes .kg-hub { fill: #118ae0; fill-opacity: .5; }
.kg-nodes .kg-ring { fill: none; stroke: #35b6e8; stroke-opacity: .38; stroke-width: 1.2; }

.kg-nodes .kg-pulse {
  transform-box: fill-box;
  transform-origin: center;
  animation: kgPulse 5.5s ease-in-out infinite;
}

.kg-nodes .kg-pulse:nth-of-type(3n) { animation-delay: 1.6s; }
.kg-nodes .kg-pulse:nth-of-type(3n+1) { animation-delay: 3.1s; }

@keyframes kgPulse {
  0%, 100% { transform: scale(1); opacity: .8; }
  50% { transform: scale(1.5); opacity: .35; }
}

.login-header,
.login-main {
  position: relative;
  z-index: 1;
  width: min(88%, 1620px);
  margin-inline: auto;
  box-sizing: border-box;
}

.login-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: clamp(64px, 8vh, 90px);
  z-index: 3;
  border-bottom: 1px solid rgba(43, 107, 159, .18);
}

.header-logo {
  --product-brand-font-size: 22px;
  --td-text-color-primary: #0e335a;
  display: inline-flex;
  text-decoration: none;
}

.language-switch { position: relative; z-index: 2; }

.language-trigger,
.language-option,
.carousel-control,
.link-button {
  font: inherit;
  cursor: pointer;
}

.language-trigger,
.carousel-control {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  color: #14568c;
  background: rgba(255, 255, 255, .78);
  border: 1px solid rgba(22, 121, 209, .28);
  border-radius: var(--app-radius-pill);
  backdrop-filter: blur(6px);
}

.language-trigger { padding: 7px 14px; }
.language-trigger:hover,
.carousel-control:hover { background: #ffffff; }

.language-dropdown {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  min-width: 132px;
  padding: 5px;
  background: #ffffff;
  border: 1px solid #d9e8f5;
  border-radius: var(--app-radius-lg);
  box-shadow: 0 14px 34px rgba(20, 70, 120, .16);
}

.language-option {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  padding: 7px 9px;
  color: #28466b;
  background: transparent;
  border: 0;
  border-radius: var(--app-radius-sm);
  text-align: left;
}

.language-option:hover,
.language-option[aria-pressed="true"] { background: #e8f3fc; }

.login-main {
  display: grid;
  grid-template-columns: minmax(0, 800px) minmax(344px, 406px);
  justify-content: space-between;
  align-items: center;
  column-gap: clamp(76px, 10vw, 240px);
  flex: 1;
  padding: 20px 0 56px;
}

.showcase-intro h1 {
  margin: 0 0 12px;
  font-size: clamp(28px, 2.55vw, 42px);
  font-weight: 700;
  letter-spacing: -.01em;
  line-height: 1.35;
  background: linear-gradient(98deg, #0d3d6e 0%, #1679d1 52%, #2fb1e6 100%);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.showcase-intro p {
  margin: 0;
  color: @login-ink-soft;
  font-size: clamp(15px, 1.1vw, 18px);
  line-height: 1.7;
}

.feature-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 20px;
}

.feature-tags span {
  padding: 7px 16px;
  color: #14568c;
  border: 1px solid rgba(22, 121, 209, .24);
  border-radius: var(--app-radius-pill);
  background: rgba(255, 255, 255, .55);
  backdrop-filter: blur(6px);
  box-shadow: 0 2px 10px rgba(22, 121, 209, .08);
  font-size: var(--app-text-md);
  white-space: nowrap;
}

.carousel {
  position: relative;
  overflow: hidden;
  margin-top: 28px;
  border: 1px solid rgba(255, 255, 255, .85);
  border-radius: 18px;
  background: rgba(255, 255, 255, .62);
  backdrop-filter: blur(10px);
  box-shadow: 0 26px 60px rgba(18, 80, 140, .16), inset 0 1px 0 rgba(255, 255, 255, .85);
}

.carousel :deep(.swiper-slide) { height: auto; }
.carousel :deep(.swiper-slide:not(.swiper-slide-active)) { pointer-events: none; }
.carousel :deep(.swiper-pagination) { bottom: 12px; }
.carousel :deep(.swiper-pagination-bullet) { background: #d1eeff; opacity: .5; }
.carousel :deep(.swiper-pagination-bullet-active) {
  width: 22px;
  border-radius: var(--app-radius-md);
  background: #8ce0ff;
  opacity: 1;
}

.carousel-control {
  position: absolute;
  z-index: 1;
  right: 12px;
  bottom: 9px;
  width: 28px;
  height: 28px;
  padding: 0;
  border-radius: 50%;
}

.diagram {
  display: flex;
  flex-direction: column;
  min-height: 365px;
  height: 100%;
  padding: 24px 24px 46px;
  box-sizing: border-box;
  color: #17456b;
  background:
    var(--ice-lattice) right -25px top -30px / 220px auto no-repeat,
    linear-gradient(120deg, #0b2445, #123f68 67%, #175781);
  color: #ebf8ff;
}

.diagram-header {
  position: relative;
  padding: 0 min(18%, 110px) 0 42px;
}
.diagram-symbol, .form-symbol {
  display: grid;
  place-items: center;
  border-radius: var(--app-radius-lg);
}
.diagram-symbol {
  position: absolute;
  top: 2px;
  left: 0;
  width: 32px;
  height: 32px;
  color: #bcefff;
  border: 1px solid #5494b9;
  background: #224d70;
}
.diagram-header h2 {
  margin: 0 0 6px;
  color: #f2fbff;
  font-size: 22px;
  font-weight: 700;
  line-height: 1.3;
}

.diagram-header p {
  margin: 0;
  color: #c4e3f5;
  font-size: var(--app-text-md);
  line-height: 1.55;
}

.diagram-canvas {
  display: flex;
  flex: 1;
  flex-direction: column;
  justify-content: center;
  margin-top: 18px;
  padding: 20px;
  border: 1px solid #dcebf5;
  border-radius: 14px;
  background-color: #f3f9ff;
  background-image: radial-gradient(#c4d9e9 .85px, transparent .85px);
  background-size: 12px 12px;
  box-shadow: 0 12px 26px rgba(25, 77, 101, .1);
}

.diagram-steps {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  align-items: stretch;
  gap: 14px;
}

.diagram-step {
  --step-border: #89c6eb;
  --step-bg: #eef8fe;
  --step-head: #d9f0fe;
  --step-color: #205b8b;
  position: relative;
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 176px;
  border: 1.5px solid var(--step-border);
  border-radius: var(--app-radius-lg);
  background: var(--step-bg);
  overflow: hidden;
  text-align: center;
}

.diagram-step--0 {
  --step-border: #a8bcee;
  --step-bg: #f1f4ff;
  --step-head: #e1e8ff;
  --step-color: #3c5087;
}

.diagram-step--2 {
  --step-border: #89d4c0;
  --step-bg: #f0fcf8;
  --step-head: #d6f3e8;
  --step-color: #277761;
}

.diagram-step h3 {
  display: grid;
  place-items: center;
  min-height: 40px;
  margin: 0;
  padding: 6px 3px;
  color: var(--step-color);
  background: var(--step-head);
  font-size: var(--app-text-md);
  font-weight: 700;
  line-height: 1.35;
}

.diagram-step ul {
  display: grid;
  align-content: center;
  flex: 1;
  gap: 7px;
  margin: 0;
  padding: 10px 8px 3px;
  list-style: none;
}

.diagram-step li {
  display: grid;
  place-items: center;
  min-height: 24px;
  padding: 3px;
  border: 1px solid color-mix(in srgb, var(--step-border) 70%, white);
  border-radius: var(--app-radius-sm);
  background: #ffffff;
  color: #365872;
  font-size: var(--app-text-sm);
  line-height: 1.25;
}

.diagram-step > p {
  margin: 8px 3px 11px;
  color: var(--step-color);
  font-size: var(--app-text-sm);
  font-weight: 650;
  line-height: 1.35;
}

.diagram-connectors {
  position: relative;
  display: flex;
  justify-content: space-around;
  height: 26px;
  margin: 0 16.67%;
  border-bottom: 2px solid #5aa4c4;
}

.diagram-connectors span {
  width: 2px;
  background: #5aa4c4;
}

.diagram-connectors span:first-child { position: absolute; left: 0; height: 100%; }
.diagram-connectors span:last-child { position: absolute; right: 0; height: 100%; }
.diagram-connectors::after {
  position: absolute;
  left: 50%;
  bottom: -14px;
  content: "";
  width: 2px;
  height: 14px;
  background: #5aa4c4;
}
.diagram-connectors::before {
  position: absolute;
  left: 50%;
  bottom: -19px;
  content: "";
  border: 6px solid transparent;
  border-top-color: #5aa4c4;
  transform: translateX(-5px);
}

.diagram-outcome {
  display: grid;
  place-items: center;
  min-height: 38px;
  margin: 20px auto 0;
  padding: 6px 14px;
  box-sizing: border-box;
  width: 74%;
  border-radius: var(--app-radius-md);
  background: linear-gradient(105deg, #1a86d8, #1668c0);
  color: #fff;
  font-size: var(--app-text-md);
  font-weight: 650;
  text-align: center;
}

.form-card {
  --td-brand-color: #1679d1;
  --td-brand-color-hover: #0f66b4;
  --td-brand-color-active: #0c579b;
  --td-brand-color-focus: #d9ecfb;
  --td-text-color-primary: #10365c;
  --td-text-color-secondary: #51708d;
  --td-text-color-placeholder: #7d94ab;
  --td-border-level-2-color: #cfdfeb;
  --td-bg-color-specialcomponent: #fbfdff;
  position: relative;
  overflow: hidden;
  box-sizing: border-box;
  padding: clamp(24px, 2.6vw, 38px);
  border: 1px solid rgba(255, 255, 255, .92);
  border-radius: 18px;
  background: rgba(255, 255, 255, .88);
  box-shadow: 0 30px 70px rgba(16, 72, 128, .18), inset 0 1px 0 rgba(255, 255, 255, .9);
  backdrop-filter: blur(14px);
}

.form-card::before {
  content: "";
  position: absolute;
  inset: 0 0 auto;
  height: 3px;
  background: linear-gradient(90deg, #164e9a, #208cdf 46%, #82e8f8);
}
.form-symbol {
  width: 42px;
  height: 42px;
  margin-bottom: 14px;
  background: #e2f2ff;
  border: 1px solid #bfdcf4;
  color: #1e65a4;
}
.form-header {
  margin-bottom: 24px;
  text-align: left;
}

.form-header h2 {
  margin: 0;
  font-size: var(--app-text-4xl);
  line-height: 1.25;
  letter-spacing: -.02em;
}

.form-header p {
  margin: 8px 0 0;
  color: @login-ink-soft;
  font-size: var(--app-text-md);
  line-height: 1.6;
}

.form-card :deep(.t-form__item) { margin-bottom: 16px; }
.form-card :deep(.t-form__label) { font-weight: 600; }
.form-card :deep(.t-input) {
  min-height: 42px;
  border-color: #cfdfeb;
  border-radius: var(--app-radius-md);
  background: #fbfdff;
}

.form-card :deep(.t-input__prefix-icon) { color: #6d89a5; }
.form-card :deep(.t-input--focused) { border-color: @login-brand; box-shadow: 0 0 0 2px #1679d124; }

.submit-button {
  min-height: 43px;
  border-color: #1679d1;
  border-radius: var(--app-radius-md);
  background: linear-gradient(105deg, #1a86d8, #1668c0);
  font-weight: 650;
  box-shadow: 0 7px 16px rgba(22, 104, 192, .22);
  transition: transform var(--app-motion-base) ease, box-shadow var(--app-motion-base) ease, background var(--app-motion-base) ease;
}

.submit-button:hover {
  background: #0f66b4;
  transform: translateY(-1px);
  box-shadow: 0 10px 22px rgba(22, 104, 192, .3);
}

.submit-button:active { transform: translateY(0); }
.oidc-button { margin-top: 12px; border-radius: var(--app-radius-md); }

.form-divider {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 20px 0 14px;
  color: #6b84a0;
  font-size: var(--app-text-md);
}

.form-divider::before,
.form-divider::after {
  content: "";
  flex: 1;
  border-top: 1px solid #dbe7f2;
}

.create-button {
  min-height: 42px;
  border-radius: var(--app-radius-md);
  font-weight: 600;
}

.form-footer {
  display: flex;
  align-items: baseline;
  justify-content: center;
  flex-wrap: wrap;
  gap: 5px 10px;
  margin-top: 20px;
  color: @login-ink-soft;
  font-size: var(--app-text-md);
}

.link-button {
  padding: 3px 0;
  border: 0;
  background: transparent;
  color: #1467b8;
  font-weight: 650;
}

.link-button:hover { text-decoration: underline; }
.link-button:disabled { opacity: .55; cursor: default; }
button:focus-visible, a:focus-visible { outline: 2px solid #52a8e9; outline-offset: 3px; }

.invite-banner {
  display: flex;
  align-items: start;
  gap: 8px;
  margin: 0 0 18px;
  padding: 10px 12px;
  border-radius: var(--app-radius-md);
  background: #e4f2fd;
  color: #1a63a8;
  font-size: var(--app-text-md);
  line-height: 1.55;
}

.invite-banner p { margin: 4px 0 0; }
.invite-banner--error { background: #fce9e7; color: #a33836; }

@media (max-width: 1080px) {
  .login-header, .login-main { width: calc(100% - 64px); }
  .login-main { grid-template-columns: minmax(0, 1fr) minmax(312px, 344px); gap: clamp(40px, 5vw, 72px); }
  .showcase-intro h1 { font-size: clamp(24px, 2.6vw, 28px); }
  .form-card { padding: 24px 20px 20px; }
}

@media (max-width: 880px) {
  .login-header { min-height: 64px; }
  .login-main {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 32px;
    padding: 12px 0 44px;
  }
  .form-card { order: -1; width: min(100%, 520px); }
  .form-header { padding-left: 56px; position: relative; }
  .form-symbol { position: absolute; left: 0; top: 2px; }
  .showcase-section { width: min(100%, 640px); }
  .showcase-intro h1 { font-size: var(--app-text-4xl); }
  .carousel { margin-top: 20px; }
  .kg-network { opacity: .45; }
}

@media (max-width: 560px) {
  .login-header, .login-main { width: calc(100% - 32px); }
  .form-card { padding: 24px 18px 22px; }
  .form-card :deep(input) { font-size: max(16px, 1rem); }
  .showcase-intro { text-align: center; }
  .feature-tags { gap: 6px; justify-content: center; }
  .feature-tags span { padding: 5px 8px; font-size: var(--app-text-sm); }
  .diagram-header { padding-right: 22%; }
  .diagram { background-size: 144px auto, auto; }
  .language-trigger, .create-button, .submit-button { min-height: 44px; }
  .diagram { min-height: 400px; padding: 18px 14px 48px; }
  .diagram-canvas { padding: 12px 9px; }
  .diagram-steps { gap: 8px; }
  .diagram-step { min-height: 158px; }
  .diagram-step h3 { font-size: var(--app-text-xs); }
  .diagram-step li { font-size: var(--app-text-2xs); }
  .diagram-step > p { font-size: var(--app-text-2xs); }
  .diagram-outcome { width: 88%; font-size: var(--app-text-sm); }
  .kg-network { opacity: .3; }
}

.showcase-intro,
.carousel,
.form-card { animation: rise .55s cubic-bezier(.22, .8, .36, 1) both; }

.carousel { animation-delay: .07s; }
.form-card { animation-delay: .12s; }

@keyframes rise {
  from { opacity: 0; transform: translateY(16px); }
}

@media (prefers-reduced-motion: reduce) {
  .showcase-intro,
  .carousel,
  .form-card,
  .kg-drift,
  .kg-nodes .kg-pulse,
  .kg-signals path,
  .login-backdrop::after { animation: none; }
}
</style>
