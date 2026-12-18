<template>
  <IntegrationLandingLayout
    :title="$t('integrations.cli.title')"
    :subtitle="$t('integrations.cli.subtitle')"
    variant="cli"
  >
    <template #actions>
      <IntegrationExternalCta
        :label="$t('integrations.cli.docs')"
        :hint="$t('integrations.cli.docsHint')"
        @click="openDocs"
      >
        <template #icon><t-icon name="code" /></template>
      </IntegrationExternalCta>
    </template>

    <template #main>
      <div class="landing-group">
        <section class="setting-drawer__section">
          <h4 class="setting-drawer__section-title">{{ $t('integrations.cli.quickstart') }}</h4>
          <ol class="landing-steps">
            <li v-for="(step, index) in steps" :key="step.key" class="landing-step">
              <span class="landing-step-num">{{ index + 1 }}</span>
              <div class="landing-step-body">
                <div class="landing-step-title">{{ $t(`integrations.cli.${step.key}Title`) }}</div>
                <p class="landing-step-desc">{{ $t(`integrations.cli.${step.description}`) }}</p>
                <t-link v-if="step.key === 'install' && downloadUrl" :href="downloadUrl" target="_blank"
                  rel="noopener noreferrer" theme="primary">{{ $t('integrations.cli.download') }}</t-link>
                <component :is="step.key === 'install' ? 'details' : 'div'" :class="{ 'cli-source-build': step.key === 'install' }">
                  <summary v-if="step.key === 'install'" class="landing-step-desc">{{ $t('integrations.cli.sourceBuild') }}</summary>
                  <p v-if="step.key === 'install'" class="landing-step-desc">{{ $t('integrations.cli.sourceBuildDesc') }}</p>
                  <div class="landing-step-embed code-toolbar">
                    <pre class="code-toolbar__code">{{ step.command }}</pre>
                    <t-button
                      class="code-toolbar__copy"
                      size="small"
                      variant="text"
                      shape="square"
                      :title="$t('integrations.cli.copy')"
                      :aria-label="$t('integrations.cli.copy')"
                      @click="copy(step.command)"
                    >
                      <t-icon name="file-copy" size="16px" />
                    </t-button>
                  </div>
                </component>
              </div>
            </li>
          </ol>
        </section>
      </div>
    </template>

    <template #aside>
      <div class="landing-group">
        <section v-for="example in examples" :key="example.key" class="setting-drawer__section">
          <h4 class="setting-drawer__section-title">{{ $t(`integrations.cli.${example.key}Title`) }}</h4>
          <p class="field-desc">{{ $t(`integrations.cli.${example.key}Desc`) }}</p>
          <div class="code-toolbar">
            <pre class="code-toolbar__code">{{ example.command }}</pre>
            <t-button
              class="code-toolbar__copy"
              size="small"
              variant="text"
              shape="square"
              :title="$t('integrations.cli.copy')"
              :aria-label="$t('integrations.cli.copy')"
              @click="copy(example.command)"
            >
              <t-icon name="file-copy" size="16px" />
            </t-button>
          </div>
        </section>
      </div>
    </template>
  </IntegrationLandingLayout>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useApiBaseUrlDisplay } from '@/composables/useApiBaseUrlDisplay'
import { copyWithToast } from '@/utils/clipboard'
import IntegrationLandingLayout from './IntegrationLandingLayout.vue'
import IntegrationExternalCta from './IntegrationExternalCta.vue'
import { CLI_EXECUTABLE, CLI_PROFILE, buildCLIConnectCommand, resolveCliDownloadUrl } from './cliIntegration'

const { apiBaseUrlDisplay } = useApiBaseUrlDisplay()
const downloadUrl = resolveCliDownloadUrl(window.__RUNTIME_CONFIG__?.CLI_DOWNLOAD_URL_BASE64, window.location.origin)
const steps = computed(() => [
  {
    key: 'install',
    description: downloadUrl ? 'installDesc' : 'installNoDownloadDesc',
    command: `cd cli &&\ngo build -o ${CLI_EXECUTABLE} . &&\nexport PATH="$PWD:$PATH"`,
  },
  {
    key: 'connect',
    description: 'connectDesc',
    command: buildCLIConnectCommand(apiBaseUrlDisplay.value, window.location.origin),
  },
  { key: 'verify', description: 'verifyDesc', command: `${CLI_EXECUTABLE} doctor\n${CLI_EXECUTABLE} kb list` },
])
const examples = [
  {
    key: 'commands',
    command: [
      'doc upload ./document.pdf --kb "KB_ID"',
      'search chunks "query" --kb "KB_ID"',
      'chat "question" --kb "KB_ID" --format text',
      'agent list',
    ].map(command => `${CLI_EXECUTABLE} ${command}`).join('\n'),
  },
  {
    key: 'mcp',
    command: JSON.stringify({
      mcpServers: {
        [CLI_PROFILE]: { command: CLI_EXECUTABLE, args: ['--profile', CLI_PROFILE, 'mcp', 'serve'] },
      },
    }, null, 2),
  },
]

const copy = (command: string) => copyWithToast(command, 'integrations.cli.copied')
const openDocs = () => {
  window.open('https://github.com/085410/LorePier/blob/main/cli/README.md', '_blank', 'noopener,noreferrer')
}
</script>

<style scoped>
.cli-source-build {
  margin-top: 10px;
}

.cli-source-build summary {
  width: fit-content;
  cursor: pointer;
}
</style>
