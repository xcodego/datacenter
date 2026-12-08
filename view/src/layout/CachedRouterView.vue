<script lang="ts">
import { KeepAlive, defineComponent, h } from 'vue'
import { RouterView } from 'vue-router'

/**
 * 用渲染函数包一层 KeepAlive。
 * SFC 模板里的 <KeepAlive> 会被当前构建链误编译成 Fragment，导致页面缓存失效。
 */
export default defineComponent({
  name: 'CachedRouterView',
  setup() {
    return () =>
      h(RouterView, null, {
        default: ({ Component, route }: { Component: any; route: { fullPath: string } }) => {
          if (!Component) return null
          return h(KeepAlive, null, {
            default: () => h(Component, { key: route.fullPath }),
          })
        },
      })
  },
})
</script>
