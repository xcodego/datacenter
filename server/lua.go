package server

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"datacenter/engine"

	gojson "github.com/goccy/go-json"
	lua "github.com/yuin/gopher-lua"
)

func validateLuaSyntax(code string) error {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	defer L.Close()
	_, err := L.LoadString(code)
	return err
}

func runLuaScript(
	ctx context.Context,
	reg *engine.Registry,
	code string,
	onPrint func(string),
	onReport func(any),
) error {
	return runLuaTaskScript(ctx, nil, reg, code, onPrint, onReport)
}

func runLuaTaskScript(
	ctx context.Context,
	stopCh <-chan struct{},
	reg *engine.Registry,
	code string,
	onPrint func(string),
	onReport func(any),
) error {
	L := lua.NewState(lua.Options{
		SkipOpenLibs: true,
	})
	defer L.Close()
	L.SetContext(ctx)

	// 加载标准库（排除 io / package / debug / 危险 os 操作）
	for _, pair := range []struct {
		name string
		fn   lua.LGFunction
	}{
		{lua.BaseLibName, lua.OpenBase},
		{lua.TabLibName, lua.OpenTable},
		{lua.StringLibName, lua.OpenString},
		{lua.MathLibName, lua.OpenMath},
		{lua.CoroutineLibName, lua.OpenCoroutine},
	} {
		L.Push(L.NewFunction(pair.fn))
		L.Push(lua.LString(pair.name))
		L.Call(1, 0)
	}
	// 移除文件加载函数
	L.SetGlobal("dofile", lua.LNil)
	L.SetGlobal("loadfile", lua.LNil)

	// 用 Go strings.Builder 重写 table.concat，避免 gopher-lua 默认实现 2000+ 项触发 registry overflow 且 O(n^2)
	overrideFastTableConcat(L)

	// 安全 os 子集：time / clock / date / difftime
	openSafeOS(L)

	// 重写 print(...) -> 实时流式输出到左侧
	L.SetGlobal("print", L.NewFunction(func(L *lua.LState) int {
		if ctx.Err() != nil {
			L.RaiseError("已取消")
			return 0
		}
		top := L.GetTop()
		parts := make([]string, top)
		for i := 1; i <= top; i++ {
			parts[i-1] = luaPrintString(L, L.Get(i))
		}
		if onPrint != nil {
			onPrint(strings.Join(parts, "\t"))
		}
		return 0
	}))

	// 注入 report(val) -> 覆盖式结构化输出到右侧
	L.SetGlobal("report", L.NewFunction(func(L *lua.LState) int {
		if onReport == nil {
			return 0
		}
		if L.GetTop() == 0 {
			onReport(nil)
			return 0
		}
		onReport(luaToGo(L.Get(1)))
		return 0
	}))

	// 优雅停止检查：正常运行为 false，点击停止或取消后变为 true
	isStopped := func() bool {
		if ctx.Err() != nil {
			return true
		}
		if stopCh == nil {
			return false
		}
		select {
		case <-stopCh:
			return true
		default:
			return false
		}
	}

	// 注入 sleep(ms) -> 支持优雅停止唤醒（仅唤醒一次，避免 while true 退化为 0ms 死循环）与 ctx 强停取消
	stopWoken := false
	L.SetGlobal("sleep", L.NewFunction(func(L *lua.LState) int {
		ms := L.CheckNumber(1)
		if ms <= 0 {
			return 0
		}
		if isStopped() && !stopWoken {
			stopWoken = true
			return 0
		}
		timer := time.NewTimer(time.Duration(float64(ms)) * time.Millisecond)
		defer timer.Stop()
		if stopCh != nil && !stopWoken {
			select {
			case <-ctx.Done():
				L.RaiseError("已取消")
			case <-stopCh:
				// 收到优雅停止信号，唤醒一次正常返回，让脚本通过 running() 自行收尾
				stopWoken = true
			case <-timer.C:
			}
		} else {
			select {
			case <-ctx.Done():
				L.RaiseError("已取消")
			case <-timer.C:
			}
		}
		return 0
	}))

	// 注入定时器模块 timer (after / every / cron)
	openTimerLib(L, ctx, stopCh, isStopped)

	// 注入高效 json 模块（基于 goccy/go-json）
	openJSONLib(L)

	// 注入引擎读写模块 engine；脚本结束前 flush/close 所有 kafka_writer
	cleanupWriters := openEngineLib(L, ctx, stopCh, isStopped, reg)
	defer cleanupWriters()

	if err := L.DoString(code); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("已取消")
		}
		return err
	}

	// 可选的全局 function loop()：有则由引擎循环调用直至停止或返回 false，没有则执行完顶层代码后正常退出
	lv := L.GetGlobal("loop")
	if lv == lua.LNil {
		return nil
	}
	loopFn, ok := lv.(*lua.LFunction)
	if !ok {
		return fmt.Errorf("全局 loop 必须是函数")
	}

	for !isStopped() {
		if err := L.CallByParam(lua.P{
			Fn:      loopFn,
			NRet:    1,
			Protect: true,
		}); err != nil {
			if ctx.Err() != nil {
				return fmt.Errorf("已取消")
			}
			return err
		}
		ret := L.Get(-1)
		L.Pop(1)
		if ret == lua.LFalse {
			break
		}
	}
	return nil
}

func openSafeOS(L *lua.LState) {
	// 先借用 OpenOs 取出安全函数，再丢弃危险函数
	L.Push(L.NewFunction(lua.OpenOs))
	L.Push(lua.LString(lua.OsLibName))
	L.Call(1, 0)
	osTbl, ok := L.GetGlobal(lua.OsLibName).(*lua.LTable)
	if !ok {
		return
	}
	safe := L.NewTable()
	for _, fn := range []string{"time", "clock", "date", "difftime"} {
		safe.RawSetString(fn, osTbl.RawGetString(fn))
	}
	L.SetGlobal(lua.OsLibName, safe)
}

func openJSONLib(L *lua.LState) {
	mod := L.NewTable()
	mod.RawSetString("encode", L.NewFunction(func(L *lua.LState) int {
		val := luaToGo(L.CheckAny(1))
		b, err := gojson.Marshal(val)
		if err != nil {
			L.RaiseError("json.encode: %v", err)
			return 0
		}
		L.Push(lua.LString(string(b)))
		return 1
	}))
	mod.RawSetString("decode", L.NewFunction(func(L *lua.LState) int {
		s := L.CheckString(1)
		var v any
		if err := gojson.Unmarshal([]byte(s), &v); err != nil {
			L.RaiseError("json.decode: %v", err)
			return 0
		}
		L.Push(goToLua(L, v))
		return 1
	}))
	L.SetGlobal("json", mod)
}

func openEngineLib(L *lua.LState, ctx context.Context, stopCh <-chan struct{}, isStopped func() bool, reg *engine.Registry) (cleanup func()) {
	mod := L.NewTable()
	registerKafkaWriterType(L)
	registerRabbitWriterType(L)

	var (
		scriptWritersMu    sync.Mutex
		scriptKafkaWriters []*engine.ScriptKafkaWriter
		scriptRabbitWriters []*engine.ScriptRabbitWriter
	)
	cleanup = func() {
		scriptWritersMu.Lock()
		defer scriptWritersMu.Unlock()
		for _, w := range scriptKafkaWriters {
			_ = w.Close()
		}
		for _, w := range scriptRabbitWriters {
			_ = w.Close()
		}
		scriptKafkaWriters = nil
		scriptRabbitWriters = nil
	}

	mod.RawSetString("list", L.NewFunction(func(L *lua.LState) int {
		if reg == nil {
			L.Push(L.NewTable())
			return 1
		}
		list := reg.List()
		out := make([]any, len(list))
		for i, item := range list {
			out[i] = item
		}
		L.Push(goToLua(L, out))
		return 1
	}))

	mod.RawSetString("browse", L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		eng, ok := reg.Get(name)
		if !ok {
			L.RaiseError("engine.browse: 未找到引擎 %q", name)
			return 0
		}
		var path engine.BrowsePath
		if L.GetTop() >= 2 && L.Get(2) != lua.LNil {
			raw, err := gojson.Marshal(luaToGo(L.Get(2)))
			if err != nil {
				L.RaiseError("engine.browse: 参数序列化失败: %v", err)
				return 0
			}
			if err := gojson.Unmarshal(raw, &path); err != nil {
				L.RaiseError("engine.browse: 参数解析失败: %v", err)
				return 0
			}
		}
		res, err := eng.Browse(ctx, path)
		if err != nil {
			L.RaiseError("engine.browse(%s): %v", name, err)
			return 0
		}
		L.Push(structToLua(L, res))
		return 1
	}))

	mod.RawSetString("query", L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		eng, ok := reg.Get(name)
		if !ok {
			L.RaiseError("engine.query: 未找到引擎 %q", name)
			return 0
		}
		var req engine.QueryRequest
		arg := L.CheckAny(2)
		if s, ok := arg.(lua.LString); ok {
			req.SQL = string(s)
		} else {
			raw, err := gojson.Marshal(luaToGo(arg))
			if err != nil {
				L.RaiseError("engine.query: 参数序列化失败: %v", err)
				return 0
			}
			if err := gojson.Unmarshal(raw, &req); err != nil {
				L.RaiseError("engine.query: 参数解析失败: %v", err)
				return 0
			}
		}
		res, err := eng.Query(ctx, req)
		if err != nil {
			L.RaiseError("engine.query(%s): %v", name, err)
			return 0
		}
		L.Push(structToLua(L, res))
		return 1
	}))

	mod.RawSetString("mutate", L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		eng, ok := reg.Get(name)
		if !ok {
			L.RaiseError("engine.mutate: 未找到引擎 %q", name)
			return 0
		}
		var req engine.MutateRequest
		arg := L.CheckAny(2)
		if s, ok := arg.(lua.LString); ok {
			req.Op = "sql"
			req.SQL = string(s)
		} else {
			raw, err := gojson.Marshal(luaToGo(arg))
			if err != nil {
				L.RaiseError("engine.mutate: 参数序列化失败: %v", err)
				return 0
			}
			if err := gojson.Unmarshal(raw, &req); err != nil {
				L.RaiseError("engine.mutate: 参数解析失败: %v", err)
				return 0
			}
		}
		res, err := eng.Mutate(ctx, req)
		if err != nil {
			L.RaiseError("engine.mutate(%s): %v", name, err)
			return 0
		}
		L.Push(structToLua(L, res))
		return 1
	}))

	mod.RawSetString("kafka_writer", L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		eng, ok := reg.Get(name)
		if !ok {
			L.RaiseError("engine.kafka_writer: 未找到引擎 %q", name)
			return 0
		}
		ka, ok := engine.AsKafkaAccess(eng)
		if !ok {
			L.RaiseError("engine.kafka_writer: 引擎 %q 不是 kafka（type=%s）", name, eng.Type())
			return 0
		}
		optsTbl := L.OptTable(2, nil)
		opts := luaKafkaWriterOpts(optsTbl)
		w, err := engine.NewScriptKafkaWriter(ka, opts)
		if err != nil {
			L.RaiseError("engine.kafka_writer(%s): %v", name, err)
			return 0
		}
		scriptWritersMu.Lock()
		scriptKafkaWriters = append(scriptKafkaWriters, w)
		scriptWritersMu.Unlock()
		return pushKafkaWriter(L, w)
	}))

	mod.RawSetString("rabbit_writer", L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		eng, ok := reg.Get(name)
		if !ok {
			L.RaiseError("engine.rabbit_writer: 未找到引擎 %q", name)
			return 0
		}
		ra, ok := engine.AsRabbitAccess(eng)
		if !ok {
			L.RaiseError("engine.rabbit_writer: 引擎 %q 不是 rabbitmq（type=%s）", name, eng.Type())
			return 0
		}
		optsTbl := L.OptTable(2, nil)
		opts := luaRabbitWriterOpts(optsTbl)
		w, err := engine.NewScriptRabbitWriter(ra, opts)
		if err != nil {
			L.RaiseError("engine.rabbit_writer(%s): %v", name, err)
			return 0
		}
		scriptWritersMu.Lock()
		scriptRabbitWriters = append(scriptRabbitWriters, w)
		scriptWritersMu.Unlock()
		return pushRabbitWriter(L, w)
	}))

	mod.RawSetString("stream", L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		sqlText := strings.TrimRight(strings.TrimSpace(L.CheckString(2)), "; \t\r\n")
		opts := L.OptTable(3, nil)
		cb := L.CheckFunction(4)
		if sqlText == "" {
			L.RaiseError("engine.stream: sql 不能为空")
			return 0
		}
		cursorRaw := ""
		batch := defaultStreamBatch
		if opts != nil {
			cursorRaw = lua.LVAsString(opts.RawGetString("cursor"))
			if n, ok := opts.RawGetString("batch").(lua.LNumber); ok && int(n) > 0 {
				batch = int(n)
			}
		}
		cursorCols, desc, err := parseStreamCursor(cursorRaw)
		if err != nil {
			L.RaiseError("engine.stream: %v", err)
			return 0
		}
		eng, ok := reg.Get(name)
		if !ok {
			L.RaiseError("engine.stream: 未找到引擎 %q", name)
			return 0
		}
		type sqlDBProvider interface {
			SQLDB() *sql.DB
		}
		provider, ok := eng.(sqlDBProvider)
		if !ok || provider.SQLDB() == nil {
			L.RaiseError("engine.stream: 引擎 %q 不支持 SQL 流式读取", name)
			return 0
		}
		quote, ph, err := streamDialect(eng.Type())
		if err != nil {
			L.RaiseError("engine.stream: %v", err)
			return 0
		}
		opt := cursorStreamOpts{
			Quote:       quote,
			Placeholder: ph,
			Cursor:      cursorCols,
			Desc:        desc,
			Batch:       batch,
		}
		count, err := streamByCursor(ctx, provider.SQLDB(), sqlText, opt,
			func(cols []string, vals []any, idx int64) (bool, error) {
				rowTbl := L.NewTable()
				for i, col := range cols {
					v := vals[i]
					if tm, ok := v.(time.Time); ok {
						v = tm.Format(time.RFC3339)
					}
					rowTbl.RawSetString(col, goToLua(L, v))
				}
				if err := L.CallByParam(lua.P{
					Fn:      cb,
					NRet:    1,
					Protect: true,
				}, rowTbl, lua.LNumber(idx)); err != nil {
					return false, err
				}
				ret := L.Get(-1)
				L.Pop(1)
				return ret != lua.LFalse, nil
			})
		if err != nil {
			if ctx.Err() != nil {
				L.RaiseError("已取消")
				return 0
			}
			L.RaiseError("engine.stream(%s): %v", name, err)
			return 0
		}
		L.Push(lua.LNumber(count))
		return 1
	}))

	stoppedFn := func() bool {
		if isStopped != nil && isStopped() {
			return true
		}
		return ctx.Err() != nil
	}
	waitWithStop := func(d time.Duration) error {
		if stoppedFn() {
			return engine.ErrKafkaConsumeStopped
		}
		timer := time.NewTimer(d)
		defer timer.Stop()
		if stopCh != nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-stopCh:
				return engine.ErrKafkaConsumeStopped
			case <-timer.C:
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			return nil
		}
	}
	luaOptInt := func(optsTbl *lua.LTable, key string) int {
		if n, ok := optsTbl.RawGetString(key).(lua.LNumber); ok {
			return int(n)
		}
		return 0
	}
	luaOptBool := func(L *lua.LState, cb *lua.LFunction, ret lua.LValue) bool {
		_ = L
		_ = cb
		return ret != lua.LFalse
	}

	// engine.consume(name, opts, fn)：Kafka / RabbitMQ 持续消费。
	mod.RawSetString("consume", L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		optsTbl := L.CheckTable(2)
		cb := L.CheckFunction(3)
		eng, ok := reg.Get(name)
		if !ok {
			L.RaiseError("engine.consume: 未找到引擎 %q", name)
			return 0
		}
		typ := strings.ToLower(eng.Type())
		switch typ {
		case "kafka":
			ka, ok := engine.AsKafkaAccess(eng)
			if !ok {
				L.RaiseError("engine.consume: 引擎 %q 不是 Kafka", name)
				return 0
			}
			topic := strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("topic")))
			groupID := strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("group_id")))
			if topic == "" {
				L.RaiseError("engine.consume: topic 不能为空")
				return 0
			}
			if groupID == "" {
				L.RaiseError("engine.consume: group_id 不能为空")
				return 0
			}
			copts := engine.KafkaConsumeOpts{Topic: topic, GroupID: groupID}
			copts.StartOffset = -2
			if n, ok := optsTbl.RawGetString("offset").(lua.LNumber); ok && float64(n) < 0 {
				copts.StartOffset = -1
			}
			copts.RetryMS = luaOptInt(optsTbl, "retry_ms")
			copts.IdleMS = luaOptInt(optsTbl, "idle_ms")
			copts.MinBytes = luaOptInt(optsTbl, "min_bytes")
			copts.MaxBytes = luaOptInt(optsTbl, "max_bytes")
			copts.MaxWaitMS = luaOptInt(optsTbl, "max_wait_ms")
			copts.CommitBatchSize = luaOptInt(optsTbl, "commit_batch_size")
			copts.CommitIntervalMS = luaOptInt(optsTbl, "commit_interval_ms")
			copts.Readers = luaOptInt(optsTbl, "readers")
			copts.Normalize()
			count, err := ka.ConsumeGroup(ctx, copts,
				func(msg engine.KafkaConsumeMessage, idx int64) (bool, error) {
					msgTbl := L.NewTable()
					msgTbl.RawSetString("partition", lua.LNumber(msg.Partition))
					msgTbl.RawSetString("offset", lua.LNumber(msg.Offset))
					msgTbl.RawSetString("key", lua.LString(msg.Key))
					msgTbl.RawSetString("value", lua.LString(msg.Value))
					msgTbl.RawSetString("time", lua.LString(msg.Time.Format(time.RFC3339)))
					if err := L.CallByParam(lua.P{Fn: cb, NRet: 1, Protect: true}, msgTbl, lua.LNumber(idx)); err != nil {
						return false, err
					}
					ret := L.Get(-1)
					L.Pop(1)
					return luaOptBool(L, cb, ret), nil
				},
				func() error { return waitWithStop(time.Duration(copts.RetryMS) * time.Millisecond) },
				func() error { return waitWithStop(time.Duration(copts.IdleMS) * time.Millisecond) },
				stoppedFn,
			)
			if err != nil {
				if ctx.Err() != nil {
					L.RaiseError("已取消")
					return 0
				}
				L.RaiseError("engine.consume(%s): %v", name, err)
				return 0
			}
			L.Push(lua.LNumber(count))
			return 1

		case "rabbitmq":
			ra, ok := engine.AsRabbitAccess(eng)
			if !ok {
				L.RaiseError("engine.consume: 引擎 %q 不是 RabbitMQ", name)
				return 0
			}
			queue := strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("queue")))
			exchange := strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("exchange")))
			if queue == "" {
				L.RaiseError("engine.consume: queue 不能为空")
				return 0
			}
			if exchange == "" {
				L.RaiseError("engine.consume: exchange 不能为空")
				return 0
			}
			ropts := engine.RabbitConsumeOpts{
				Queue:       queue,
				Exchange:    exchange,
				RoutingKey:  lua.LVAsString(optsTbl.RawGetString("routing_key")),
				RetryMS:     luaOptInt(optsTbl, "retry_ms"),
				IdleMS:      luaOptInt(optsTbl, "idle_ms"),
				Readers:     luaOptInt(optsTbl, "readers"),
				Prefetch:    luaOptInt(optsTbl, "prefetch"),
				ReconnectMS: luaOptInt(optsTbl, "reconnect_ms"),
			}
			vhost := strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("vhost")))
			if vhost == "" {
				vhost = strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("database")))
			}
			if vhost == "" {
				vhost = ra.VHost()
			}
			ropts.VHost = vhost
			ropts.Normalize()
			count, err := ra.ConsumeQueue(ctx, ropts,
				func(msg engine.RabbitConsumeMessage, idx int64) (bool, error) {
					msgTbl := rabbitMsgToLua(L, msg)
					if err := L.CallByParam(lua.P{Fn: cb, NRet: 1, Protect: true}, msgTbl, lua.LNumber(idx)); err != nil {
						return false, err
					}
					ret := L.Get(-1)
					L.Pop(1)
					return luaOptBool(L, cb, ret), nil
				},
				func() error { return waitWithStop(time.Duration(ropts.RetryMS) * time.Millisecond) },
				func() error { return waitWithStop(time.Duration(ropts.IdleMS) * time.Millisecond) },
				stoppedFn,
			)
			if err != nil {
				if ctx.Err() != nil {
					L.RaiseError("已取消")
					return 0
				}
				L.RaiseError("engine.consume(%s): %v", name, err)
				return 0
			}
			L.Push(lua.LNumber(count))
			return 1

		default:
			L.RaiseError("engine.consume: 引擎类型 %q 不支持（仅 kafka / rabbitmq）", eng.Type())
			return 0
		}
	}))

	// engine.consume_batch(name, opts, fn)：Kafka / RabbitMQ 攒批消费。
	mod.RawSetString("consume_batch", L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		optsTbl := L.CheckTable(2)
		cb := L.CheckFunction(3)
		eng, ok := reg.Get(name)
		if !ok {
			L.RaiseError("engine.consume_batch: 未找到引擎 %q", name)
			return 0
		}
		typ := strings.ToLower(eng.Type())
		switch typ {
		case "kafka":
			ka, ok := engine.AsKafkaAccess(eng)
			if !ok {
				L.RaiseError("engine.consume_batch: 引擎 %q 不是 Kafka", name)
				return 0
			}
			topic := strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("topic")))
			groupID := strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("group_id")))
			if topic == "" {
				L.RaiseError("engine.consume_batch: topic 不能为空")
				return 0
			}
			if groupID == "" {
				L.RaiseError("engine.consume_batch: group_id 不能为空")
				return 0
			}
			copts := engine.KafkaConsumeOpts{Topic: topic, GroupID: groupID}
			copts.StartOffset = -2
			if n, ok := optsTbl.RawGetString("offset").(lua.LNumber); ok && float64(n) < 0 {
				copts.StartOffset = -1
			}
			copts.RetryMS = luaOptInt(optsTbl, "retry_ms")
			copts.IdleMS = luaOptInt(optsTbl, "idle_ms")
			copts.MinBytes = luaOptInt(optsTbl, "min_bytes")
			copts.MaxBytes = luaOptInt(optsTbl, "max_bytes")
			copts.MaxWaitMS = luaOptInt(optsTbl, "max_wait_ms")
			copts.Readers = luaOptInt(optsTbl, "readers")
			copts.BatchMax = luaOptInt(optsTbl, "batch_max")
			copts.BatchMS = luaOptInt(optsTbl, "batch_ms")
			copts.Normalize()
			count, err := ka.ConsumeGroupBatch(ctx, copts,
				func(msgs []engine.KafkaConsumeMessage, batchIdx int64) (bool, error) {
					arr := L.NewTable()
					for i, msg := range msgs {
						msgTbl := L.NewTable()
						msgTbl.RawSetString("partition", lua.LNumber(msg.Partition))
						msgTbl.RawSetString("offset", lua.LNumber(msg.Offset))
						msgTbl.RawSetString("key", lua.LString(msg.Key))
						msgTbl.RawSetString("value", lua.LString(msg.Value))
						msgTbl.RawSetString("time", lua.LString(msg.Time.Format(time.RFC3339)))
						arr.RawSetInt(i+1, msgTbl)
					}
					if err := L.CallByParam(lua.P{Fn: cb, NRet: 1, Protect: true}, arr, lua.LNumber(batchIdx)); err != nil {
						return false, err
					}
					ret := L.Get(-1)
					L.Pop(1)
					return luaOptBool(L, cb, ret), nil
				},
				func() error { return waitWithStop(time.Duration(copts.RetryMS) * time.Millisecond) },
				func() error { return waitWithStop(time.Duration(copts.IdleMS) * time.Millisecond) },
				stoppedFn,
			)
			if err != nil {
				if ctx.Err() != nil {
					L.RaiseError("已取消")
					return 0
				}
				L.RaiseError("engine.consume_batch(%s): %v", name, err)
				return 0
			}
			L.Push(lua.LNumber(count))
			return 1

		case "rabbitmq":
			ra, ok := engine.AsRabbitAccess(eng)
			if !ok {
				L.RaiseError("engine.consume_batch: 引擎 %q 不是 RabbitMQ", name)
				return 0
			}
			queue := strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("queue")))
			exchange := strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("exchange")))
			if queue == "" {
				L.RaiseError("engine.consume_batch: queue 不能为空")
				return 0
			}
			if exchange == "" {
				L.RaiseError("engine.consume_batch: exchange 不能为空")
				return 0
			}
			ropts := engine.RabbitConsumeOpts{
				Queue:       queue,
				Exchange:    exchange,
				RoutingKey:  lua.LVAsString(optsTbl.RawGetString("routing_key")),
				RetryMS:     luaOptInt(optsTbl, "retry_ms"),
				IdleMS:      luaOptInt(optsTbl, "idle_ms"),
				Readers:     luaOptInt(optsTbl, "readers"),
				Prefetch:    luaOptInt(optsTbl, "prefetch"),
				ReconnectMS: luaOptInt(optsTbl, "reconnect_ms"),
				BatchMax:    luaOptInt(optsTbl, "batch_max"),
				BatchMS:     luaOptInt(optsTbl, "batch_ms"),
				BatchMode:   true,
			}
			vhost := strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("vhost")))
			if vhost == "" {
				vhost = strings.TrimSpace(lua.LVAsString(optsTbl.RawGetString("database")))
			}
			if vhost == "" {
				vhost = ra.VHost()
			}
			ropts.VHost = vhost
			ropts.Normalize()
			count, err := ra.ConsumeQueueBatch(ctx, ropts,
				func(msgs []engine.RabbitConsumeMessage, batchIdx int64) (bool, error) {
					arr := L.NewTable()
					for i, msg := range msgs {
						arr.RawSetInt(i+1, rabbitMsgToLua(L, msg))
					}
					if err := L.CallByParam(lua.P{Fn: cb, NRet: 1, Protect: true}, arr, lua.LNumber(batchIdx)); err != nil {
						return false, err
					}
					ret := L.Get(-1)
					L.Pop(1)
					return luaOptBool(L, cb, ret), nil
				},
				func() error { return waitWithStop(time.Duration(ropts.RetryMS) * time.Millisecond) },
				func() error { return waitWithStop(time.Duration(ropts.IdleMS) * time.Millisecond) },
				stoppedFn,
			)
			if err != nil {
				if ctx.Err() != nil {
					L.RaiseError("已取消")
					return 0
				}
				L.RaiseError("engine.consume_batch(%s): %v", name, err)
				return 0
			}
			L.Push(lua.LNumber(count))
			return 1

		default:
			L.RaiseError("engine.consume_batch: 引擎类型 %q 不支持（仅 kafka / rabbitmq）", eng.Type())
			return 0
		}
	}))

	L.SetGlobal("engine", mod)
	return cleanup
}

func rabbitMsgToLua(L *lua.LState, msg engine.RabbitConsumeMessage) *lua.LTable {
	msgTbl := L.NewTable()
	msgTbl.RawSetString("exchange", lua.LString(msg.Exchange))
	msgTbl.RawSetString("routing_key", lua.LString(msg.RoutingKey))
	msgTbl.RawSetString("key", lua.LString(msg.RoutingKey))
	msgTbl.RawSetString("value", lua.LString(msg.Body))
	msgTbl.RawSetString("body", lua.LString(msg.Body))
	msgTbl.RawSetString("content_type", lua.LString(msg.ContentType))
	msgTbl.RawSetString("redelivered", lua.LBool(msg.Redelivered))
	if !msg.Time.IsZero() {
		msgTbl.RawSetString("time", lua.LString(msg.Time.Format(time.RFC3339)))
	} else {
		msgTbl.RawSetString("time", lua.LString(""))
	}
	return msgTbl
}

func overrideFastTableConcat(L *lua.LState) {
	tbl, ok := L.GetGlobal(lua.TabLibName).(*lua.LTable)
	if !ok {
		return
	}
	tbl.RawSetString("concat", L.NewFunction(func(L *lua.LState) int {
		list := L.CheckTable(1)
		sep := L.OptString(2, "")
		i := L.OptInt(3, 1)
		j := L.OptInt(4, list.MaxN())
		if i > j {
			L.Push(lua.LString(""))
			return 1
		}
		var b strings.Builder
		for idx := i; idx <= j; idx++ {
			if idx > i && sep != "" {
				b.WriteString(sep)
			}
			v := list.RawGetInt(idx)
			switch x := v.(type) {
			case lua.LString:
				b.WriteString(string(x))
			case lua.LNumber:
				b.WriteString(x.String())
			default:
				L.RaiseError("invalid value (%s) at index %d in table for 'concat'", v.Type().String(), idx)
				return 0
			}
		}
		L.Push(lua.LString(b.String()))
		return 1
	}))
}

func structToLua(L *lua.LState, v any) lua.LValue {
	switch res := v.(type) {
	case *engine.QueryResult:
		if res == nil {
			return lua.LNil
		}
		tbl := L.NewTable()
		if len(res.Columns) > 0 {
			cols := L.NewTable()
			for i, c := range res.Columns {
				cols.RawSetInt(i+1, lua.LString(c))
			}
			tbl.RawSetString("columns", cols)
		}
		if len(res.Rows) > 0 {
			rows := L.NewTable()
			for i, row := range res.Rows {
				rt := L.NewTable()
				for j, cell := range row {
					rt.RawSetInt(j+1, goToLua(L, cell))
				}
				rows.RawSetInt(i+1, rt)
			}
			tbl.RawSetString("rows", rows)
		}
		if len(res.Docs) > 0 {
			docs := L.NewTable()
			for i, doc := range res.Docs {
				docs.RawSetInt(i+1, goToLua(L, doc))
			}
			tbl.RawSetString("docs", docs)
		}
		if res.Raw != nil {
			tbl.RawSetString("raw", goToLua(L, res.Raw))
		}
		if res.Limit != 0 {
			tbl.RawSetString("limit", lua.LNumber(res.Limit))
		}
		if res.Offset != 0 {
			tbl.RawSetString("offset", lua.LNumber(res.Offset))
		}
		if res.HasMore {
			tbl.RawSetString("has_more", lua.LTrue)
		}
		if res.Message != "" {
			tbl.RawSetString("message", lua.LString(res.Message))
		}
		return tbl
	case *engine.MutateResult:
		if res == nil {
			return lua.LNil
		}
		tbl := L.NewTable()
		tbl.RawSetString("affected", lua.LNumber(res.Affected))
		if res.Message != "" {
			tbl.RawSetString("message", lua.LString(res.Message))
		}
		if res.Raw != nil {
			tbl.RawSetString("raw", goToLua(L, res.Raw))
		}
		return tbl
	}
	b, err := gojson.Marshal(v)
	if err != nil {
		return lua.LNil
	}
	var out any
	if err := gojson.Unmarshal(b, &out); err != nil {
		return lua.LNil
	}
	return goToLua(L, out)
}

// luaPrintString 把 print 的单个参数转成输出文本：table 转为单行 JSON，
// 避免输出 "table: 0x..." 这类内存地址；其它类型保持 tostring 语义。
func luaPrintString(L *lua.LState, lv lua.LValue) string {
	if tbl, ok := lv.(*lua.LTable); ok {
		// 关闭 HTML 转义，避免 "<循环引用>" 被输出成 \u003c
		if b, err := gojson.MarshalWithOption(luaToGo(tbl), gojson.DisableHTMLEscape()); err == nil {
			return string(b)
		}
	}
	return L.ToStringMeta(lv).String()
}

func luaToGo(lv lua.LValue) any {
	return luaToGoSeen(lv, map[*lua.LTable]bool{})
}

// luaToGoSeen 递归转换；seen 记录当前递归路径上的 table，遇到循环引用时输出占位符，避免无限递归。
func luaToGoSeen(lv lua.LValue, seen map[*lua.LTable]bool) any {
	switch v := lv.(type) {
	case *lua.LNilType:
		return nil
	case lua.LBool:
		return bool(v)
	case lua.LString:
		return string(v)
	case lua.LNumber:
		f := float64(v)
		if !math.IsNaN(f) && !math.IsInf(f, 0) && f == math.Trunc(f) && f >= math.MinInt64 && f <= math.MaxInt64 {
			return int64(f)
		}
		return f
	case *lua.LTable:
		if seen[v] {
			return "<循环引用>"
		}
		seen[v] = true
		defer delete(seen, v)

		maxn := v.MaxN()
		if maxn == 0 {
			// 空表或纯 map
			m := make(map[string]any)
			v.ForEach(func(k, val lua.LValue) {
				m[luaKeyString(k)] = luaToGoSeen(val, seen)
			})
			return m
		}
		// 检查是否全部为 1..maxn 的连续整数键
		count := 0
		isArray := true
		v.ForEach(func(k, _ lua.LValue) {
			count++
			if kn, ok := k.(lua.LNumber); !ok || float64(kn) != math.Trunc(float64(kn)) || int(kn) < 1 || int(kn) > maxn {
				isArray = false
			}
		})
		if isArray && count == maxn {
			arr := make([]any, maxn)
			for i := 1; i <= maxn; i++ {
				arr[i-1] = luaToGoSeen(v.RawGetInt(i), seen)
			}
			return arr
		}
		m := make(map[string]any, count)
		v.ForEach(func(k, val lua.LValue) {
			m[luaKeyString(k)] = luaToGoSeen(val, seen)
		})
		return m
	default:
		// 函数、userdata、协程等无法序列化的值：输出类型名而不是内存地址
		return "<" + lv.Type().String() + ">"
	}
}

// luaKeyString 把 table 的键转为 JSON 对象的 key；table/函数等作为键时不输出地址。
func luaKeyString(k lua.LValue) string {
	switch kv := k.(type) {
	case lua.LString:
		return string(kv)
	case lua.LNumber, lua.LBool:
		return kv.String()
	default:
		return "<" + k.Type().String() + ">"
	}
}

func goToLua(L *lua.LState, v any) lua.LValue {
	if v == nil {
		return lua.LNil
	}
	switch val := v.(type) {
	case bool:
		return lua.LBool(val)
	case string:
		return lua.LString(val)
	case []byte:
		return lua.LString(string(val))
	case int:
		return lua.LNumber(val)
	case int8:
		return lua.LNumber(val)
	case int16:
		return lua.LNumber(val)
	case int32:
		return lua.LNumber(val)
	case int64:
		return lua.LNumber(val)
	case uint:
		return lua.LNumber(val)
	case uint8:
		return lua.LNumber(val)
	case uint16:
		return lua.LNumber(val)
	case uint32:
		return lua.LNumber(val)
	case uint64:
		return lua.LNumber(val)
	case float32:
		return lua.LNumber(val)
	case float64:
		return lua.LNumber(val)
	case time.Time:
		return lua.LString(val.Format(time.RFC3339))
	case []string:
		tbl := L.NewTable()
		for i, item := range val {
			tbl.RawSetInt(i+1, lua.LString(item))
		}
		return tbl
	case []any:
		tbl := L.NewTable()
		for i, item := range val {
			tbl.RawSetInt(i+1, goToLua(L, item))
		}
		return tbl
	case [][]any:
		tbl := L.NewTable()
		for i, row := range val {
			rt := L.NewTable()
			for j, cell := range row {
				rt.RawSetInt(j+1, goToLua(L, cell))
			}
			tbl.RawSetInt(i+1, rt)
		}
		return tbl
	case map[string]any:
		tbl := L.NewTable()
		for k, item := range val {
			tbl.RawSetString(k, goToLua(L, item))
		}
		return tbl
	case []map[string]any:
		tbl := L.NewTable()
		for i, item := range val {
			tbl.RawSetInt(i+1, goToLua(L, item))
		}
		return tbl
	default:
		return lua.LString(fmt.Sprint(val))
	}
}
