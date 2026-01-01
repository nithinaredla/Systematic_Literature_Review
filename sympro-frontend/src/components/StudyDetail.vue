<template>
  <q-card v-if="study">
    <q-card-section>
      <div class="text-subtitle1">{{ study.title }}</div>
      <div class="text-caption">{{ study.author }} — {{ study.year }}</div>
    </q-card-section>

    <q-card-section>
      <div><strong>Abstract</strong></div>
      <div class="q-mt-xs" style="white-space:pre-wrap">{{ study.abstract }}</div>
    </q-card-section>

    <q-separator />

    <q-card-section>
      <div><strong>AI Suggestion</strong></div>
      <div>{{ study.aiSuggestion }} ({{ study.aiConfidence }})</div>
      <div class="q-mt-sm"><strong>Reason:</strong> {{ study.aiReason }}</div>
    </q-card-section>

    <q-card-actions align="right">
      <q-btn dense label="Include" color="positive" @click="$emit('decision', 'included')" />
      <q-btn dense label="Exclude" color="negative" @click="$emit('decision', 'excluded')" />
    </q-card-actions>
  </q-card>
</template>

<script setup>
defineProps({ study: Object });
</script>
