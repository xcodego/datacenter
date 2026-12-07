import { type Completion, type CompletionContext, type CompletionResult } from '@codemirror/autocomplete'

/** 可提示的 Redis 数据命令（不含 KEYS / 管理命令） */
export const REDIS_COMMANDS: string[] = [
  // 通用
  'PING', 'ECHO', 'SELECT', 'AUTH', 'HELLO', 'QUIT',
  'EXISTS', 'DEL', 'UNLINK', 'TYPE', 'TTL', 'PTTL',
  'EXPIRE', 'PEXPIRE', 'EXPIREAT', 'PEXPIREAT', 'PERSIST', 'EXPIRETIME', 'PEXPIRETIME',
  'RENAME', 'RENAMENX', 'COPY', 'TOUCH', 'DUMP', 'RESTORE', 'RANDOMKEY',
  'SCAN', 'DBSIZE', 'TIME', 'WAIT',
  // String
  'GET', 'SET', 'SETEX', 'SETNX', 'PSETEX', 'MGET', 'MSET', 'MSETNX',
  'GETDEL', 'GETEX', 'GETSET', 'GETRANGE', 'SETRANGE',
  'APPEND', 'STRLEN', 'INCR', 'INCRBY', 'INCRBYFLOAT', 'DECR', 'DECRBY',
  'LCS', 'SUBSTR',
  // Hash
  'HGET', 'HSET', 'HMGET', 'HMSET', 'HGETALL', 'HDEL', 'HEXISTS',
  'HKEYS', 'HVALS', 'HLEN', 'HINCRBY', 'HINCRBYFLOAT', 'HSETNX',
  'HSTRLEN', 'HRANDFIELD', 'HSCAN', 'HSETEX', 'HGETEX',
  // List
  'LPUSH', 'RPUSH', 'LPUSHX', 'RPUSHX', 'LPOP', 'RPOP', 'LLEN',
  'LRANGE', 'LINDEX', 'LSET', 'LTRIM', 'LINSERT', 'LREM',
  'LMOVE', 'BLMOVE', 'BLPOP', 'BRPOP', 'BRPOPLPUSH', 'RPOPLPUSH',
  'LMPOP', 'BLMPOP', 'LPOS',
  // Set
  'SADD', 'SREM', 'SMEMBERS', 'SISMEMBER', 'SMISMEMBER', 'SCARD',
  'SUNION', 'SUNIONSTORE', 'SINTER', 'SINTERSTORE', 'SINTERCARD',
  'SDIFF', 'SDIFFSTORE', 'SMOVE', 'SPOP', 'SRANDMEMBER', 'SSCAN',
  // Sorted Set
  'ZADD', 'ZREM', 'ZRANGE', 'ZREVRANGE', 'ZRANGEBYSCORE', 'ZREVRANGEBYSCORE',
  'ZRANGEBYLEX', 'ZREVRANGEBYLEX', 'ZRANGESTORE',
  'ZSCORE', 'ZMSCORE', 'ZRANK', 'ZREVRANK', 'ZCARD', 'ZCOUNT', 'ZLEXCOUNT',
  'ZINCRBY', 'ZPOPMIN', 'ZPOPMAX', 'BZPOPMIN', 'BZPOPMAX',
  'ZMPOP', 'BZMPOP', 'ZREMRANGEBYRANK', 'ZREMRANGEBYSCORE', 'ZREMRANGEBYLEX',
  'ZUNION', 'ZUNIONSTORE', 'ZINTER', 'ZINTERSTORE', 'ZINTERCARD',
  'ZDIFF', 'ZDIFFSTORE', 'ZSCAN', 'ZRANDMEMBER',
  // Stream
  'XADD', 'XREAD', 'XREADGROUP', 'XRANGE', 'XREVRANGE', 'XLEN', 'XDEL', 'XTRIM',
  'XGROUP', 'XACK', 'XPENDING', 'XCLAIM', 'XAUTOCLAIM', 'XINFO', 'XSETID',
  // Geo
  'GEOADD', 'GEODIST', 'GEOHASH', 'GEOPOS', 'GEOSEARCH', 'GEOSEARCHSTORE',
  'GEORADIUS', 'GEORADIUSBYMEMBER',
  // Bitmap / Bitfield
  'SETBIT', 'GETBIT', 'BITCOUNT', 'BITPOS', 'BITOP', 'BITFIELD', 'BITFIELD_RO',
  // HyperLogLog
  'PFADD', 'PFCOUNT', 'PFMERGE',
  // Pub/Sub（只提示非阻塞相关）
  'PUBLISH', 'PUBSUB',
  // JSON (RedisJSON，若未装模块会由服务端报错)
  'JSON.GET', 'JSON.SET', 'JSON.DEL', 'JSON.TYPE', 'JSON.ARRAPPEND', 'JSON.OBJKEYS',
]

const OPTIONS: Completion[] = REDIS_COMMANDS.map((label) => ({
  label,
  type: 'keyword',
  boost: label.length <= 6 ? 1 : 0,
}))

/** CodeMirror 补全：提示当前行命令名（不含 KEYS/管理命令） */
export function redisCompletionSource(context: CompletionContext): CompletionResult | null {
  const line = context.state.doc.lineAt(context.pos)
  const before = line.text.slice(0, context.pos - line.from)
  // 仅在命令名位置提示（行首 token），参数区不刷命令列表
  const m = before.match(/^\s*([A-Za-z_][\w.]*)?$/)
  if (!m) return null
  const prefix = m[1] || ''
  if (!prefix && !context.explicit) return null
  const from = line.from + (before.length - prefix.length)
  return {
    from,
    options: OPTIONS,
    validFor: /^[A-Za-z_][\w.]*$/,
  }
}
