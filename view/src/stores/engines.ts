import { reactive } from 'vue'
import { ws } from '@/ws'

export type EngineItem = {
  name: string
  type: string
  info?: Record<string, unknown>
  error?: string
  health?: 'ok' | 'bad' | 'unknown' | 'checking'
}

export type EngineCaps = {
  /** TiDB 风格左侧导航工作台 */
  workbench: boolean
  /** 左侧对象列表（tables/collections/indexes）；false 时仅 queries */
  objects: boolean
  /** 左侧 saved queries 导航；Kafka 等不需要 */
  queries: boolean
  /** 左侧对象名 */
  objectLabel: 'tables' | 'collections' | 'indexes' | 'topics' | 'queues'
  objectKind: 'table' | 'collection' | 'index' | 'topic' | 'queue'
  /** 可查看/编辑表结构 */
  schemaEdit: boolean
  /** 可编辑索引（MySQL/TiDB） */
  indexEdit: boolean
  /** 可新建表 */
  createTable: boolean
  /** 物化视图导航 */
  mviews: boolean
  /** RisingWave sink 导航 */
  sinks: boolean
  /** RabbitMQ exchange 导航 */
  exchanges: boolean
  /** Kafka consumer group 导航 */
  consumerGroups: boolean
  /** 标识符引用风格 */
  quoteStyle: 'mysql' | 'pg' | 'none'
  /** 查询语言 */
  queryLang: 'sql' | 'mongo-js' | 'es-dsl' | 'redis' | 'kafka' | 'rabbitmq'
  /** SELECT 必须 LIMIT */
  requireLimit: boolean
  /** UPDATE/DELETE 必须 WHERE */
  requireWhere: boolean
  /** CodeMirror SQL dialect tip */
  sqlDialect: 'mysql' | 'postgresql' | 'clickhouse'
}

const state = reactive({
  list: [] as EngineItem[],
  loaded: false,
  tables: {} as Record<string, string[]>,
  tablesLoading: {} as Record<string, boolean>,
})

export function getEngineCaps(type?: string): EngineCaps {
  switch (type) {
    case 'mysql':
    case 'tidb':
      return {
        workbench: true,
        objects: true,
        queries: true,
        objectLabel: 'tables',
        objectKind: 'table',
        schemaEdit: true,
        indexEdit: true,
        createTable: true,
        mviews: false,
        sinks: false,
        exchanges: false,
        consumerGroups: false,
        quoteStyle: 'mysql',
        queryLang: 'sql',
        requireLimit: true,
        requireWhere: true,
        sqlDialect: 'mysql',
      }
    case 'doris':
      return {
        workbench: true,
        objects: true,
        queries: true,
        objectLabel: 'tables',
        objectKind: 'table',
        schemaEdit: true,
        indexEdit: true, // 倒排索引 INDEX ... USING INVERTED（非 MySQL BTREE）
        createTable: true,
        mviews: true,
        sinks: false,
        exchanges: false,
        consumerGroups: false,
        quoteStyle: 'mysql',
        queryLang: 'sql',
        requireLimit: true,
        requireWhere: true,
        sqlDialect: 'mysql',
      }
    case 'clickhouse':
      return {
        workbench: true,
        objects: true,
        queries: true,
        objectLabel: 'tables',
        objectKind: 'table',
        schemaEdit: false, // 已有表结构只读；新建表走 create 向导
        indexEdit: true, // 跳数索引 INDEX ... TYPE bloom_filter/minmax/...
        createTable: true,
        mviews: true, // MATERIALIZED VIEW（TO 目标表 / 自带 ENGINE）
        sinks: false,
        exchanges: false,
        consumerGroups: false,
        quoteStyle: 'mysql',
        queryLang: 'sql',
        requireLimit: true,
        requireWhere: false, // CH 少用 UPDATE/DELETE
        sqlDialect: 'clickhouse',
      }
    case 'risingwave':
      return {
        workbench: true,
        objects: true,
        queries: true,
        objectLabel: 'tables',
        objectKind: 'table',
        schemaEdit: true, // ADD / DROP / ALTER COLUMN + COMMENT ON COLUMN
        indexEdit: true, // CREATE INDEX / DROP INDEX
        createTable: true,
        mviews: true,
        sinks: true,
        exchanges: false,
        consumerGroups: false,
        quoteStyle: 'pg',
        queryLang: 'sql',
        requireLimit: true,
        requireWhere: true,
        sqlDialect: 'postgresql',
      }
    case 'mongo':
    case 'mongo_shared':
      return {
        workbench: true,
        objects: true,
        queries: true,
        objectLabel: 'collections',
        objectKind: 'collection',
        schemaEdit: false,
        indexEdit: false,
        createTable: false,
        mviews: false,
        sinks: false,
        exchanges: false,
        consumerGroups: false,
        quoteStyle: 'none',
        queryLang: 'mongo-js',
        requireLimit: false,
        requireWhere: false,
        sqlDialect: 'mysql',
      }
    case 'elasticsearch':
      return {
        workbench: true,
        objects: true,
        queries: true,
        objectLabel: 'indexes',
        objectKind: 'index',
        schemaEdit: true,
        indexEdit: false,
        createTable: true,
        mviews: false,
        sinks: false,
        exchanges: false,
        consumerGroups: false,
        quoteStyle: 'none',
        queryLang: 'es-dsl',
        requireLimit: false,
        requireWhere: false,
        sqlDialect: 'mysql',
      }
    case 'redis':
    case 'redis_cluster':
      return {
        workbench: true,
        objects: false,
        queries: true,
        objectLabel: 'tables',
        objectKind: 'table',
        schemaEdit: false,
        indexEdit: false,
        createTable: false,
        mviews: false,
        sinks: false,
        exchanges: false,
        consumerGroups: false,
        quoteStyle: 'none',
        queryLang: 'redis',
        requireLimit: false,
        requireWhere: false,
        sqlDialect: 'mysql',
      }
    case 'kafka':
      return {
        workbench: true,
        objects: true,
        queries: false,
        objectLabel: 'topics',
        objectKind: 'topic',
        schemaEdit: true,
        indexEdit: false,
        createTable: true,
        mviews: false,
        sinks: false,
        exchanges: false,
        consumerGroups: false,
        quoteStyle: 'none',
        queryLang: 'kafka',
        requireLimit: false,
        requireWhere: false,
        sqlDialect: 'mysql',
      }
    case 'rabbitmq':
      return {
        workbench: true,
        objects: true,
        queries: false,
        objectLabel: 'queues',
        objectKind: 'queue',
        schemaEdit: false,
        indexEdit: false,
        createTable: true,
        mviews: false,
        sinks: false,
        exchanges: true,
        consumerGroups: false,
        quoteStyle: 'none',
        queryLang: 'rabbitmq',
        requireLimit: false,
        requireWhere: false,
        sqlDialect: 'mysql',
      }
    default:
      return {
        workbench: false,
        objects: false,
        queries: true,
        objectLabel: 'tables',
        objectKind: 'table',
        schemaEdit: false,
        indexEdit: false,
        createTable: false,
        mviews: false,
        sinks: false,
        exchanges: false,
        consumerGroups: false,
        quoteStyle: 'mysql',
        queryLang: 'sql',
        requireLimit: false,
        requireWhere: false,
        sqlDialect: 'mysql',
      }
  }
}

/** @deprecated use getEngineCaps().workbench */
export function isSQLTreeEngine(type?: string) {
  return getEngineCaps(type).workbench && getEngineCaps(type).queryLang === 'sql'
}

export function useEngines() {
  async function refresh() {
    const list: EngineItem[] = (await ws.request('list_engines')) || []
    for (const e of list) {
      e.health = 'checking'
    }
    // 先返回列表，健康检查在后台并行更新状态
    state.list = list
    state.loaded = true

    // 必须遍历 state.list（Proxy），不能改赋值前的原始对象，否则界面卡在「检查中」
    void Promise.all(
      state.list.map(async (e) => {
        try {
          await ws.request('health', { engine: e.name })
          e.health = 'ok'
        } catch {
          e.health = 'bad'
        }
      }),
    )
  }

  async function loadTables(engineName: string, force = false) {
    if (!force && state.tables[engineName]) return
    state.tablesLoading[engineName] = true
    try {
      const data = await ws.request('browse', { engine: engineName, path: {} })
      state.tables[engineName] = (data?.nodes || [])
        .filter((n: any) => n.kind === 'table' || n.kind === 'collection' || n.kind === 'index')
        .map((n: any) => n.name as string)
    } catch {
      state.tables[engineName] = []
    } finally {
      state.tablesLoading[engineName] = false
    }
  }

  return { state, refresh, loadTables }
}
