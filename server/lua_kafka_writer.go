package server

import (
	"fmt"

	"datacenter/engine"

	lua "github.com/yuin/gopher-lua"
)

const luaKafkaWriterTypeName = "datacenter.kafka_writer"

func registerKafkaWriterType(L *lua.LState) {
	mt := L.NewTypeMetatable(luaKafkaWriterTypeName)
	L.SetField(mt, "__index", L.SetFuncs(L.NewTable(), map[string]lua.LGFunction{
		"write": luaKafkaWriterWrite,
		"flush": luaKafkaWriterFlush,
		"close": luaKafkaWriterClose,
	}))
}

func pushKafkaWriter(L *lua.LState, w *engine.ScriptKafkaWriter) int {
	ud := L.NewUserData()
	ud.Value = w
	L.SetMetatable(ud, L.GetTypeMetatable(luaKafkaWriterTypeName))
	L.Push(ud)
	return 1
}

func checkKafkaWriter(L *lua.LState, n int) *engine.ScriptKafkaWriter {
	ud := L.CheckUserData(n)
	w, ok := ud.Value.(*engine.ScriptKafkaWriter)
	if !ok || w == nil {
		L.ArgError(n, "kafka_writer expected")
		return nil
	}
	return w
}

func luaKafkaWriterWrite(L *lua.LState) int {
	w := checkKafkaWriter(L, 1)
	arg := L.CheckAny(2)
	items, err := luaArgToProduceItems(arg)
	if err != nil {
		L.RaiseError("kafka_writer:write: %v", err)
		return 0
	}
	msgs, err := engine.ParseProduceMessages(items, "")
	if err != nil {
		L.RaiseError("kafka_writer:write: %v", err)
		return 0
	}
	if err := w.Write(L.Context(), msgs); err != nil {
		L.RaiseError("kafka_writer:write: %v", err)
		return 0
	}
	L.Push(lua.LNumber(len(msgs)))
	return 1
}

func luaKafkaWriterFlush(L *lua.LState) int {
	w := checkKafkaWriter(L, 1)
	if err := w.Flush(); err != nil {
		L.RaiseError("kafka_writer:flush: %v", err)
		return 0
	}
	return 0
}

func luaKafkaWriterClose(L *lua.LState) int {
	w := checkKafkaWriter(L, 1)
	if err := w.Close(); err != nil {
		L.RaiseError("kafka_writer:close: %v", err)
		return 0
	}
	return 0
}

func luaArgToProduceItems(arg lua.LValue) ([]map[string]any, error) {
	v := luaToGo(arg)
	switch t := v.(type) {
	case map[string]any:
		return []map[string]any{t}, nil
	case []any:
		items := make([]map[string]any, 0, len(t))
		for i, it := range t {
			m, ok := it.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("message[%d] must be a table", i)
			}
			items = append(items, m)
		}
		return items, nil
	default:
		return nil, fmt.Errorf("expected message table or array of tables")
	}
}

func luaKafkaWriterOpts(tbl *lua.LTable) engine.KafkaWriterOpts {
	var opts engine.KafkaWriterOpts
	if tbl == nil {
		opts.Normalize()
		return opts
	}
	opts.BatchSize = luaOptIntFromTable(tbl, "batch_size")
	opts.BatchMS = luaOptIntFromTable(tbl, "batch_ms")
	opts.ReconnectMS = luaOptIntFromTable(tbl, "reconnect_ms")
	if n, ok := tbl.RawGetString("batch_bytes").(lua.LNumber); ok && int64(n) > 0 {
		opts.BatchBytes = int64(n)
	}
	opts.Normalize()
	return opts
}

func luaOptIntFromTable(tbl *lua.LTable, key string) int {
	v := tbl.RawGetString(key)
	if n, ok := v.(lua.LNumber); ok {
		return int(n)
	}
	return 0
}
