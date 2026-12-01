<template>
  <div class="flex min-h-screen flex-col text-foreground">
    <div class="at-container-legal mx-auto w-full flex-1 px-4 pb-16 pt-[88px] sm:px-6">
      <div v-if="loading" class="flex justify-center py-20">
        <Loader2 class="h-7 w-7 animate-spin text-muted-foreground" />
      </div>

      <div v-else class="atelier-card rounded-[16px] bg-card p-6 md:p-10">
        <h1 class="at-h1 mb-7 border-b pb-5">
          {{ title }}
        </h1>

        <div
          v-if="content"
          class="prose prose-gray max-w-none theme-prose dark:prose-invert md:prose-lg prose-headings:font-bold prose-headings:tracking-tight prose-a:no-underline"
          v-html="content"
        ></div>

        <AtelierEmptyState
          v-else
          size="card"
          icon="inbox"
          :title="t('common.noContent')"
          :description="t('emptyState.default')"
          :action-label="t('nav.home')"
          action-to="/"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Loader2 } from 'lucide-vue-next'
import AtelierEmptyState from './components/AtelierEmptyState.vue'
import { useLegal } from '../../composables/useLegal'

const { t } = useI18n()

const props = defineProps<{
  type: 'terms' | 'privacy'
}>()

const { loading, title, content } = useLegal(() => props.type)
</script>
