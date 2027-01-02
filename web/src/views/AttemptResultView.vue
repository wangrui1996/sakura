<script setup>
import {useRoute} from 'vue-router'
import PageState from '../components/PageState.vue'
import ResultReview from '../features/attempt/components/ResultReview.vue'
import {attemptService,takeResult} from '../features/attempt/services/attemptService.js'
import {useAttempt} from '../features/attempt/composables/useAttempt.js'
const id=useRoute().params.id
const {data,loading,error,retry}=useAttempt(signal=>takeResult(id) ?? attemptService(id).result(signal))
</script>
<template>
  <PageState :loading="loading" :error="error" @retry="retry">
    <ResultReview v-if="data" :attempt="data" />
  </PageState>
</template>
