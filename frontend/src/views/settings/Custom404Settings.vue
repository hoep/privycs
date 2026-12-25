<template>
  <div class="scard">
    <div class="scard-h">
      <span class="ci"><ExclamationTriangleIcon class="h-5 w-5" /></span>
      <div>
        <b>Custom 404 Page</b>
        <div class="sub">
          The branded page shown for not-found routes &mdash; in the app, on the
          standard site, and on every Web Access proxy. Global, one page for the
          whole deployment.
        </div>
      </div>
      <div class="btnbar" style="margin:0 0 0 auto">
        <button @click="load" :disabled="loading" class="btn btn-ghost btn-sm">
          <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loading }" /> Refresh
        </button>
        <button @click="save" :disabled="saving" class="btn btn-primary btn-sm">
          <CheckIcon v-if="!saving" class="h-4 w-4" />
          <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
          Save
        </button>
      </div>
    </div>

    <div class="scard-b">
      <div class="c404-grid">
        <!-- ---------------- editor ---------------- -->
        <div class="c404-editor">
          <label class="c404-row c404-toggle">
            <div>
              <div class="c404-lbl">Enable custom page</div>
              <div class="c404-help">Off = the built-in default page.</div>
            </div>
            <AppSwitch v-model="form.enabled" size="md" />
          </label>

          <label class="c404-row c404-toggle">
            <div>
              <div class="c404-lbl">Advanced: raw HTML mode</div>
              <div class="c404-help">Replace the whole page with your own HTML document.</div>
            </div>
            <AppSwitch :model-value="form.mode === 'html'" size="md"
              @update:model-value="v => form.mode = v ? 'html' : 'fields'" />
          </label>

          <!-- fields mode -->
          <template v-if="form.mode !== 'html'">
            <div class="c404-row">
              <label class="c404-lbl" for="c404-title">Title</label>
              <input id="c404-title" v-model="form.title" class="c404-input" maxlength="160" />
            </div>
            <div class="c404-row">
              <label class="c404-lbl" for="c404-l1">Line 1</label>
              <textarea id="c404-l1" v-model="form.line1" class="c404-input" rows="2" maxlength="400" />
            </div>
            <div class="c404-row">
              <label class="c404-lbl" for="c404-l2">Line 2</label>
              <textarea id="c404-l2" v-model="form.line2" class="c404-input" rows="2" maxlength="400" />
            </div>

            <div class="c404-two">
              <div class="c404-row">
                <label class="c404-lbl" for="c404-bl">Button label</label>
                <input id="c404-bl" v-model="form.button_label" class="c404-input" maxlength="60" />
              </div>
              <div class="c404-row">
                <label class="c404-lbl" for="c404-bt">Button target</label>
                <input id="c404-bt" v-model="form.button_target" class="c404-input" placeholder="/" />
              </div>
            </div>
            <div class="c404-two">
              <div class="c404-row">
                <label class="c404-lbl" for="c404-sl">Second button (optional)</label>
                <input id="c404-sl" v-model="form.secondary_label" class="c404-input" maxlength="60" />
              </div>
              <div class="c404-row">
                <label class="c404-lbl" for="c404-st">Second target</label>
                <input id="c404-st" v-model="form.secondary_target" class="c404-input" />
              </div>
            </div>

            <div class="c404-row">
              <label class="c404-lbl" for="c404-hint">Footer hint (optional)</label>
              <input id="c404-hint" v-model="form.hint" class="c404-input" maxlength="120" />
            </div>

            <div class="c404-two">
              <div class="c404-row">
                <label class="c404-lbl" for="c404-accent">Accent colour</label>
                <div class="c404-color">
                  <input id="c404-accent" type="color" v-model="form.accent" class="c404-swatch" />
                  <input v-model="form.accent" class="c404-input" maxlength="7" style="max-width:120px" />
                </div>
              </div>
              <label class="c404-row c404-toggle" style="align-self:end">
                <div class="c404-lbl">Animation</div>
                <AppSwitch v-model="form.animation" size="md" />
              </label>
            </div>

            <div class="c404-row">
              <div class="c404-lbl">Custom image (optional, replaces the animation)</div>
              <div class="c404-img">
                <img v-if="form.image_data_uri" :src="form.image_data_uri" class="c404-thumb" alt="" />
                <div class="c404-imgbtns">
                  <label class="btn btn-ghost btn-sm" :class="{ 'is-busy': uploading }">
                    <input type="file" accept="image/png,image/jpeg,image/webp,image/gif,image/svg+xml"
                      style="display:none" @change="onImage" :disabled="uploading" />
                    {{ uploading ? 'Uploading...' : (form.image_data_uri ? 'Replace' : 'Upload') }}
                  </label>
                  <button v-if="form.image_data_uri" @click="form.image_data_uri = ''"
                    class="btn btn-ghost btn-sm">Remove</button>
                </div>
                <div class="c404-help">PNG, JPEG, WebP, GIF or SVG, max {{ maxImageKB }} KB. Embedded into the page.</div>
              </div>
            </div>
          </template>

          <!-- html mode -->
          <div v-else class="c404-row">
            <label class="c404-lbl" for="c404-html">Full HTML document</label>
            <textarea id="c404-html" v-model="form.custom_html" class="c404-input c404-code"
              rows="16" spellcheck="false" placeholder="<!DOCTYPE html>..." />
            <div class="c404-help">
              Served verbatim for 404s from nginx and Web Access, scripts included. Inside
              the app it is shown in a sandbox without scripts. Leave empty to fall back to
              the built-in page.
            </div>
          </div>
        </div>

        <!-- ---------------- live preview ---------------- -->
        <div class="c404-preview">
          <div class="c404-lbl" style="margin-bottom:8px">Live preview (follows your OS light/dark)</div>
          <div class="c404-frame">
            <iframe ref="frame" title="404 preview" sandbox="" class="c404-iframe"></iframe>
          </div>
          <div class="c404-help" style="margin-top:8px">
            Rendered by the gateway &mdash; exactly what visitors get.
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { serverText, tr } from '@/i18n'
import { reactive, ref, onMounted, watch } from 'vue'
import { apiRequest, buildApiUrl } from '@/config/api'
import { useToast } from '@/composables/useToast'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import {
  ExclamationTriangleIcon, ArrowPathIcon, CheckIcon,
} from '@heroicons/vue/24/outline'

const { showSuccess, showError } = useToast()

const maxImageKB = 200
const loading = ref(false)
const saving = ref(false)
const uploading = ref(false)
const frame = ref(null)

const form = reactive({
  mode: 'fields',
  enabled: false,
  code: '404',
  kicker: '',
  title: '',
  line1: '',
  line2: '',
  button_label: '',
  button_target: '/',
  secondary_label: '',
  secondary_target: '',
  hint: '',
  accent: '#00cdab',
  animation: true,
  image_data_uri: '',
  custom_html: '',
})

async function load() {
  loading.value = true
  try {
    const data = await apiRequest('/api/v1/admin/branding/error-page')
    if (data) Object.assign(form, data)
  } catch (e) {
    showError(tr('Failed to load 404 config'), e?.message || '')
  } finally {
    loading.value = false
  }
  refreshPreview()
}

async function save() {
  saving.value = true
  try {
    await apiRequest('/api/v1/admin/branding/error-page', {
      method: 'PUT',
      body: JSON.stringify({ ...form }),
    })
    showSuccess(tr('404 page saved'), tr('Live on every surface now.'))
  } catch (e) {
    showError(tr('Save failed'), e?.message || '')
  } finally {
    saving.value = false
  }
}

async function onImage(ev) {
  const file = ev.target.files?.[0]
  if (!file) return
  if (file.size > maxImageKB * 1024) {
    showError(tr('Image too large'), tr('Max {0} KB.', [maxImageKB]))
    ev.target.value = ''
    return
  }
  uploading.value = true
  try {
    const fd = new FormData()
    fd.append('image', file)
    const csrf = document.cookie.split('; ').find(r => r.startsWith('csrf-token='))?.split('=')[1] || ''
    const res = await fetch(buildApiUrl('/api/v1/admin/branding/error-page/image'), {
      method: 'POST', credentials: 'include',
      // X-Requested-With is required by the gateway's CSRF check for signed-in
      // requests; without it every upload was refused with 401.
      headers: { 'X-CSRF-Token': csrf, 'X-Requested-With': 'XMLHttpRequest' },
      body: fd,
    })
    if (!res.ok) throw new Error(serverText((await res.json().catch(() => ({})))?.message) || `HTTP ${res.status}`)
    const data = await res.json()
    form.image_data_uri = data.image_data_uri
    showSuccess(tr('Image embedded'))
  } catch (e) {
    showError(tr('Upload failed'), e?.message || '')
  } finally {
    uploading.value = false
    ev.target.value = ''
  }
}

// The preview is rendered SERVER-side (POST /preview) so it is byte-identical to
// what visitors receive, then shown in a sandboxed iframe so raw-HTML mode cannot
// touch this page. Debounced.
let previewTimer = null
async function refreshPreview() {
  try {
    const csrf = document.cookie.split('; ').find(r => r.startsWith('csrf-token='))?.split('=')[1] || ''
    const res = await fetch(buildApiUrl('/api/v1/admin/branding/error-page/preview'), {
      method: 'POST', credentials: 'include',
      // X-Requested-With is required by the gateway's CSRF check; without it
      // every preview was refused with 401 and the frame stayed empty.
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf, 'X-Requested-With': 'XMLHttpRequest' },
      body: JSON.stringify({ ...form }),
    })
    if (!res.ok) return
    if (frame.value) frame.value.srcdoc = await res.text()
  } catch { /* preview is best-effort */ }
}

watch(form, () => {
  clearTimeout(previewTimer)
  previewTimer = setTimeout(refreshPreview, 350)
}, { deep: true })

onMounted(load)
</script>

<style scoped>
.c404-grid { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 24px; }
@media (max-width: 1100px) { .c404-grid { grid-template-columns: 1fr; } }

.c404-editor { display: flex; flex-direction: column; gap: 16px; }
.c404-row { display: flex; flex-direction: column; gap: 6px; }
.c404-two { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
@media (max-width: 560px) { .c404-two { grid-template-columns: 1fr; } }

.c404-lbl { font-size: 13px; font-weight: 600; color: var(--fg); }
.c404-help { font-size: 12px; color: var(--fg-2); }
.c404-toggle { flex-direction: row; align-items: center; justify-content: space-between; gap: 16px; }

.c404-input {
  width: 100%; font: inherit; font-size: 14px; color: var(--fg);
  background: var(--ui-input, var(--card)); border: 1px solid var(--line);
  border-radius: 10px; padding: 9px 12px; resize: vertical;
}
.c404-input:focus { outline: none; border-color: var(--teal); }
.c404-code { font-family: var(--mono); font-size: 12.5px; line-height: 1.5; }

.c404-color { display: flex; align-items: center; gap: 10px; }
.c404-swatch { width: 42px; height: 34px; padding: 0; border: 1px solid var(--line); border-radius: 8px; background: none; cursor: pointer; }

.c404-img { display: flex; flex-direction: column; gap: 8px; }
.c404-thumb { max-width: 180px; max-height: 120px; border-radius: 10px; border: 1px solid var(--line); }
.c404-imgbtns { display: flex; gap: 10px; align-items: center; }
.is-busy { opacity: .6; pointer-events: none; }

.c404-preview { position: sticky; top: 12px; align-self: start; }
.c404-frame { border: 1px solid var(--line); border-radius: 12px; overflow: hidden; background: var(--card); }
.c404-iframe { width: 100%; height: 460px; border: 0; display: block; }
</style>
