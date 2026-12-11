package server

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	lua "github.com/yuin/gopher-lua"
)

func openTimerLib(L *lua.LState, ctx context.Context, stopCh <-chan struct{}, isStopped func() bool) {
	mod := L.NewTable()

	// timer.after(ms, fn) -> bool (true 表示已执行，false 表示在等待期间收到停止信号未执行)
	mod.RawSetString("after", L.NewFunction(func(L *lua.LState) int {
		ms := float64(L.CheckNumber(1))
		fn := L.CheckFunction(2)
		if isStopped() {
			L.Push(lua.LFalse)
			return 1
		}
		if ms > 0 {
			timer := time.NewTimer(time.Duration(ms * float64(time.Millisecond)))
			defer timer.Stop()
			if stopCh != nil {
				select {
				case <-ctx.Done():
					L.RaiseError("已取消")
					return 0
				case <-stopCh:
					L.Push(lua.LFalse)
					return 1
				case <-timer.C:
				}
			} else {
				select {
				case <-ctx.Done():
					L.RaiseError("已取消")
					return 0
				case <-timer.C:
				}
			}
		}
		if isStopped() {
			L.Push(lua.LFalse)
			return 1
		}
		if err := L.CallByParam(lua.P{Fn: fn, NRet: 0, Protect: true}); err != nil {
			L.RaiseError("timer.after: %v", err)
			return 0
		}
		L.Push(lua.LTrue)
		return 1
	}))

	// timer.every(ms, fn [, immediate]) -> count
	// 每隔 ms 毫秒执行一次 fn(tick)，fn 返回 false 或收到停止信号时优雅退出。
	mod.RawSetString("every", L.NewFunction(func(L *lua.LState) int {
		ms := float64(L.CheckNumber(1))
		if ms <= 0 {
			L.ArgError(1, "interval ms must be > 0")
			return 0
		}
		fn := L.CheckFunction(2)
		immediate := false
		if L.GetTop() >= 3 {
			immediate = lua.LVAsBool(L.Get(3))
		}

		interval := time.Duration(ms * float64(time.Millisecond))
		var count int64

		invoke := func() bool {
			count++
			if err := L.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}, lua.LNumber(count)); err != nil {
				L.RaiseError("timer.every: %v", err)
				return false
			}
			ret := L.Get(-1)
			L.Pop(1)
			return ret != lua.LFalse
		}

		if immediate {
			if isStopped() {
				L.Push(lua.LNumber(0))
				return 1
			}
			if !invoke() {
				L.Push(lua.LNumber(count))
				return 1
			}
		}

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			if isStopped() {
				L.Push(lua.LNumber(count))
				return 1
			}
			if stopCh != nil {
				select {
				case <-ctx.Done():
					L.RaiseError("已取消")
					return 0
				case <-stopCh:
					L.Push(lua.LNumber(count))
					return 1
				case <-ticker.C:
				}
			} else {
				select {
				case <-ctx.Done():
					L.RaiseError("已取消")
					return 0
				case <-ticker.C:
				}
			}
			if isStopped() {
				L.Push(lua.LNumber(count))
				return 1
			}
			if !invoke() {
				L.Push(lua.LNumber(count))
				return 1
			}
		}
	}))

	// timer.cron(expr, fn) -> count
	// 支持 5 位 (分 时 日 月 周) 或 6 位 (秒 分 时 日 月 周) cron 表达式。
	mod.RawSetString("cron", L.NewFunction(func(L *lua.LState) int {
		expr := L.CheckString(1)
		fn := L.CheckFunction(2)
		sched, err := parseCronExpr(expr)
		if err != nil {
			L.RaiseError("timer.cron: %v", err)
			return 0
		}
		var count int64
		for {
			if isStopped() {
				L.Push(lua.LNumber(count))
				return 1
			}
			next, ok := sched.next(time.Now())
			if !ok {
				L.RaiseError("timer.cron: 找不到下一次触发时间")
				return 0
			}
			wait := time.Until(next)
			if wait > 0 {
				t := time.NewTimer(wait)
				if stopCh != nil {
					select {
					case <-ctx.Done():
						t.Stop()
						L.RaiseError("已取消")
						return 0
					case <-stopCh:
						t.Stop()
						L.Push(lua.LNumber(count))
						return 1
					case <-t.C:
					}
				} else {
					select {
					case <-ctx.Done():
						t.Stop()
						L.RaiseError("已取消")
						return 0
					case <-t.C:
					}
				}
			}
			if isStopped() {
				L.Push(lua.LNumber(count))
				return 1
			}
			count++
			if err := L.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}, lua.LNumber(count)); err != nil {
				L.RaiseError("timer.cron: %v", err)
				return 0
			}
			ret := L.Get(-1)
			L.Pop(1)
			if ret == lua.LFalse {
				L.Push(lua.LNumber(count))
				return 1
			}
		}
	}))

	L.SetGlobal("timer", mod)
}

type cronSchedule struct {
	sec   [60]bool
	min   [60]bool
	hour  [24]bool
	dom   [32]bool // 1..31
	month [13]bool // 1..12
	dow   [7]bool  // 0..6 (0=Sunday)
}

func parseCronExpr(expr string) (*cronSchedule, error) {
	fields := strings.Fields(expr)
	var secStr, minStr, hourStr, domStr, monStr, dowStr string
	switch len(fields) {
	case 5:
		secStr = "0"
		minStr, hourStr, domStr, monStr, dowStr = fields[0], fields[1], fields[2], fields[3], fields[4]
	case 6:
		secStr, minStr, hourStr, domStr, monStr, dowStr = fields[0], fields[1], fields[2], fields[3], fields[4], fields[5]
	default:
		return nil, fmt.Errorf("cron 表达式需要 5 位(分 时 日 月 周)或 6 位(秒 分 时 日 月 周)，当前为 %d 位", len(fields))
	}

	var s cronSchedule
	if err := fillCronField(secStr, 0, 59, s.sec[:], false); err != nil {
		return nil, fmt.Errorf("秒字段无效: %w", err)
	}
	if err := fillCronField(minStr, 0, 59, s.min[:], false); err != nil {
		return nil, fmt.Errorf("分字段无效: %w", err)
	}
	if err := fillCronField(hourStr, 0, 23, s.hour[:], false); err != nil {
		return nil, fmt.Errorf("时字段无效: %w", err)
	}
	if err := fillCronField(domStr, 1, 31, s.dom[:], false); err != nil {
		return nil, fmt.Errorf("日字段无效: %w", err)
	}
	if err := fillCronField(monStr, 1, 12, s.month[:], false); err != nil {
		return nil, fmt.Errorf("月字段无效: %w", err)
	}
	if err := fillCronField(dowStr, 0, 7, s.dow[:], true); err != nil {
		return nil, fmt.Errorf("周字段无效: %w", err)
	}
	return &s, nil
}

func fillCronField(raw string, minVal, maxVal int, bits []bool, isDOW bool) error {
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return fmt.Errorf("空分段")
		}
		step := 1
		rangePart := part
		if strings.Contains(part, "/") {
			sp := strings.Split(part, "/")
			if len(sp) != 2 {
				return fmt.Errorf("无效步长 %q", part)
			}
			rangePart = sp[0]
			n, err := strconv.Atoi(sp[1])
			if err != nil || n <= 0 {
				return fmt.Errorf("无效步长 %q", part)
			}
			step = n
		}

		var lo, hi int
		if rangePart == "*" {
			lo, hi = minVal, maxVal
			if isDOW {
				hi = 6
			}
		} else if strings.Contains(rangePart, "-") {
			rp := strings.Split(rangePart, "-")
			if len(rp) != 2 {
				return fmt.Errorf("无效范围 %q", part)
			}
			var err1, err2 error
			lo, err1 = strconv.Atoi(rp[0])
			hi, err2 = strconv.Atoi(rp[1])
			if err1 != nil || err2 != nil || lo < minVal || hi > maxVal || lo > hi {
				return fmt.Errorf("范围越界 %q", part)
			}
		} else {
			v, err := strconv.Atoi(rangePart)
			if err != nil || v < minVal || v > maxVal {
				return fmt.Errorf("数值越界 %q", part)
			}
			lo, hi = v, v
		}

		for v := lo; v <= hi; v += step {
			idx := v
			if isDOW && idx == 7 {
				idx = 0
			}
			bits[idx] = true
		}
	}
	return nil
}

// next computes the next matching timestamp strictly after from (truncated to second).
func (s *cronSchedule) next(from time.Time) (time.Time, bool) {
	t := from.Truncate(time.Second).Add(time.Second)
	limit := t.AddDate(5, 0, 0)
	for !t.After(limit) {
		if !s.month[int(t.Month())] {
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
			continue
		}
		if !s.dom[t.Day()] || !s.dow[int(t.Weekday())] {
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
			continue
		}
		if !s.hour[t.Hour()] {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, t.Location())
			continue
		}
		if !s.min[t.Minute()] {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute()+1, 0, 0, t.Location())
			continue
		}
		if !s.sec[t.Second()] {
			t = t.Add(time.Second)
			continue
		}
		return t, true
	}
	return time.Time{}, false
}
