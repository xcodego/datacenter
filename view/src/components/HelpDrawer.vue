<template>
  <el-drawer
    :model-value="modelValue"
    :title="title"
    size="940px"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="help-layout">
      <aside class="help-nav">
        <div
          v-for="sec in sections"
          :key="sec.id"
          class="help-nav-item"
          :class="{ active: activeId === sec.id }"
          @click="activeId = sec.id"
        >
          {{ sec.title }}
        </div>
      </aside>

      <div class="help-body">
        <div v-if="currentSection" class="help-section">
          <h3>{{ currentSection.title }}</h3>
          <p v-if="currentSection.desc" class="help-desc">{{ currentSection.desc }}</p>

          <template v-for="(blk, idx) in currentSection.blocks" :key="idx">
            <h4 v-if="blk.kind === 'h4'">{{ blk.text }}</h4>
            <p v-else-if="blk.kind === 'p'">{{ blk.text }}</p>
            <ul v-else-if="blk.kind === 'ul'">
              <li v-for="(item, i) in blk.items" :key="i">{{ item }}</li>
            </ul>
            <table v-else-if="blk.kind === 'table'" class="help-table">
              <thead>
                <tr>
                  <th v-for="(h, i) in blk.headers" :key="i">{{ h }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(row, rIdx) in blk.rows" :key="rIdx">
                  <td v-for="(cell, cIdx) in row" :key="cIdx">{{ cell }}</td>
                </tr>
              </tbody>
            </table>
            <pre v-else-if="blk.kind === 'code'" class="help-code">{{ blk.code }}</pre>
          </template>
        </div>
      </div>
    </div>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'

export type HelpBlock =
  | { kind: 'h4'; text: string }
  | { kind: 'p'; text: string }
  | { kind: 'ul'; items: string[] }
  | { kind: 'table'; headers: string[]; rows: string[][] }
  | { kind: 'code'; code: string }

export type HelpSection = {
  id: string
  title: string
  desc?: string
  blocks: HelpBlock[]
}

const props = defineProps<{
  modelValue: boolean
  title: string
  sections: HelpSection[]
  defaultSectionId?: string
}>()

const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void }>()

const activeId = ref('')

watch(
  () => [props.modelValue, props.sections, props.defaultSectionId] as const,
  ([open, secs, defId]) => {
    if (!secs.length) {
      activeId.value = ''
      return
    }
    if (open && defId && secs.some((s) => s.id === defId)) {
      activeId.value = defId
      return
    }
    if (!activeId.value || !secs.some((s) => s.id === activeId.value)) {
      activeId.value = defId && secs.some((s) => s.id === defId) ? defId : secs[0].id
    }
  },
  { immediate: true },
)

const currentSection = computed(
  () => props.sections.find((s) => s.id === activeId.value) ?? props.sections[0] ?? null,
)
</script>

<style scoped>
.help-layout {
  display: flex;
  height: 100%;
  gap: 16px;
  min-height: 0;
}

.help-nav {
  width: 200px;
  flex-shrink: 0;
  border-right: 1px solid #ebeef5;
  padding-right: 10px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.help-nav-item {
  padding: 8px 10px;
  border-radius: 5px;
  font-size: 13px;
  color: #606266;
  cursor: pointer;
  user-select: none;
}

.help-nav-item:hover {
  background: #f5f7fa;
  color: #303133;
}

.help-nav-item.active {
  background: #ecf5ff;
  color: #409eff;
  font-weight: 600;
}

.help-body {
  flex: 1;
  min-width: 0;
  overflow-y: auto;
  padding-right: 8px;
  font-size: 13px;
  line-height: 1.65;
  color: #303133;
}

.help-section h3 {
  margin: 0 0 10px 0;
  font-size: 16px;
  color: #303133;
}

.help-section h4 {
  margin: 16px 0 6px 0;
  font-size: 14px;
  color: #303133;
}

.help-section p {
  margin: 0 0 8px 0;
}

.help-section ul {
  margin: 0 0 10px 0;
  padding-left: 18px;
}

.help-section li {
  margin-bottom: 4px;
}

.help-desc {
  margin: 0 0 10px 0;
  color: #606266;
}

.help-table {
  width: 100%;
  border-collapse: collapse;
  margin: 6px 0 12px 0;
  font-size: 12px;
}

.help-table th,
.help-table td {
  border: 1px solid #ebeef5;
  padding: 6px 8px;
  text-align: left;
  vertical-align: top;
}

.help-table th {
  background: #f5f7fa;
  font-weight: 600;
  color: #303133;
}

.help-code {
  margin: 4px 0 12px 0;
  padding: 10px 12px;
  border-radius: 6px;
  background: #1e1e1e;
  color: #d4d4d4;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.55;
  overflow-x: auto;
  white-space: pre;
}
</style>
