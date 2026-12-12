package server

import (
	"strings"

	"datacenter/engine"

	lua "github.com/yuin/gopher-lua"
)

const luaRabbitWriterTypeName = "datacenter.rabbit_writer"

func registerRabbitWriterType(L *lua.LState) {
	mt := L.NewTypeMetatable(luaRabbitWriterTypeName)
	L.SetField(mt, "__index", L.SetFuncs(L.NewTable(), map[string]lua.LGFunction{
		"write": luaRabbitWriterWrite,
		"flush": luaRabbitWriterFlush,
		"close": luaRabbitWriterClose,
	}))
}

func pushRabbitWriter(L *lua.LState, w *engine.ScriptRabbitWriter) int {
	ud := L.NewUserData()
	ud.Value = w
	L.SetMetatable(ud, L.GetTypeMetatable(luaRabbitWriterTypeName))
	L.Push(ud)
	return 1
}

func checkRabbitWriter(L *lua.LState, n int) *engine.ScriptRabbitWriter {
	ud := L.CheckUserData(n)
	w, ok := ud.Value.(*engine.ScriptRabbitWriter)
	if !ok || w == nil {
		L.ArgError(n, "rabbit_writer expected")
		return nil
	}
	return w
}

func luaRabbitWriterWrite(L *lua.LState) int {
	w := checkRabbitWriter(L, 1)
	arg := L.CheckAny(2)
	items, err := luaArgToProduceItems(arg)
	if err != nil {
		L.RaiseError("rabbit_writer:write: %v", err)
		return 0
	}
	msgs, err := engine.ParseRabbitPubMessages(items, engine.RabbitPubMessage{})
	if err != nil {
		L.RaiseError("rabbit_writer:write: %v", err)
		return 0
	}
	if err := w.Write(L.Context(), msgs); err != nil {
		L.RaiseError("rabbit_writer:write: %v", err)
		return 0
	}
	L.Push(lua.LNumber(len(msgs)))
	return 1
}

func luaRabbitWriterFlush(L *lua.LState) int {
	w := checkRabbitWriter(L, 1)
	if err := w.Flush(); err != nil {
		L.RaiseError("rabbit_writer:flush: %v", err)
		return 0
	}
	return 0
}

func luaRabbitWriterClose(L *lua.LState) int {
	w := checkRabbitWriter(L, 1)
	if err := w.Close(); err != nil {
		L.RaiseError("rabbit_writer:close: %v", err)
		return 0
	}
	return 0
}

func luaRabbitWriterOpts(tbl *lua.LTable) engine.RabbitWriterOpts {
	var opts engine.RabbitWriterOpts
	if tbl == nil {
		opts.Normalize()
		return opts
	}
	opts.BatchSize = luaOptIntFromTable(tbl, "batch_size")
	opts.BatchMS = luaOptIntFromTable(tbl, "batch_ms")
	opts.ReconnectMS = luaOptIntFromTable(tbl, "reconnect_ms")
	if s := strings.TrimSpace(lua.LVAsString(tbl.RawGetString("vhost"))); s != "" {
		opts.VHost = s
	} else if s := strings.TrimSpace(lua.LVAsString(tbl.RawGetString("database"))); s != "" {
		opts.VHost = s
	}
	opts.Normalize()
	return opts
}
